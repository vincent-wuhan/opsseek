package knowledge

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"opsseek/backend/engine"
)

type Document struct {
	ID        string         `json:"id"`
	Title     string         `json:"title,omitempty"`
	Content   string         `json:"content"`
	SourceURI string         `json:"source_uri,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	UpdatedAt time.Time      `json:"updated_at,omitempty"`
}

type sourceDocument struct {
	KnowledgeBaseID string
	Document
	Ordinal       int
	PositionStart int
	PositionEnd   int
}

type keywordScore func(title, body string, terms []string) float64

func search(ctx context.Context, query engine.KnowledgeQuery, documents []sourceDocument, scoreKeyword keywordScore) (engine.RetrievalResult, error) {
	terms := knowledgeTerms(query.Query)
	if len(terms) == 0 {
		return engine.RetrievalResult{}, fmt.Errorf("knowledge query must contain searchable terms")
	}
	topK := query.TopK
	if topK == 0 {
		topK = 5
	}
	type match struct {
		chunk     engine.KnowledgeChunk
		citation  engine.KnowledgeCitation
		updatedAt time.Time
	}
	var matches []match
	for _, document := range documents {
		if err := ctx.Err(); err != nil {
			return engine.RetrievalResult{}, err
		}
		if !matchesKnowledgeMetadata(document.Metadata, query.MetadataFilters) {
			continue
		}
		title := strings.ToLower(document.Title)
		body := strings.ToLower(document.Content)
		score := scoreKeyword(title, body, terms)
		if score > 0 {
			id := fmt.Sprintf("%s:%s:%d", document.KnowledgeBaseID, document.ID, document.PositionStart)
			matches = append(matches, match{
				chunk:     engine.KnowledgeChunk{ID: id, KnowledgeBaseID: document.KnowledgeBaseID, DocumentID: document.ID, Title: document.Title, Content: document.Content, SourceURI: document.SourceURI, Score: score, Metadata: document.Metadata, Untrusted: true},
				citation:  engine.KnowledgeCitation{ChunkID: id, Title: document.Title, SourceURI: document.SourceURI, Start: document.PositionStart, End: document.PositionEnd, Score: score},
				updatedAt: document.UpdatedAt,
			})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].chunk.Score != matches[j].chunk.Score {
			return matches[i].chunk.Score > matches[j].chunk.Score
		}
		return matches[i].updatedAt.After(matches[j].updatedAt)
	})
	result := engine.RetrievalResult{}
	seen := make(map[string]bool)
	remaining := query.MaxContentBytes
	if remaining == 0 {
		remaining = 12000
	}
	for _, candidate := range matches {
		key := strings.Join(strings.Fields(strings.ToLower(candidate.chunk.Content)), " ")
		if seen[key] {
			continue
		}
		seen[key] = true
		candidate.chunk.Content = truncateBytesUTF8(candidate.chunk.Content, remaining)
		if candidate.chunk.Content == "" {
			break
		}
		candidate.citation.End = candidate.citation.Start + len(candidate.chunk.Content)
		result.Chunks = append(result.Chunks, candidate.chunk)
		result.Citations = append(result.Citations, candidate.citation)
		remaining -= len(candidate.chunk.Content)
		if len(result.Chunks) >= topK || remaining == 0 {
			break
		}
	}
	return result.Normalize(), nil
}

func chunkDocuments(knowledgeBaseID string, documents []Document) []sourceDocument {
	const chunkBytes = 2400
	chunks := make([]sourceDocument, 0)
	for _, document := range documents {
		for start, ordinal := 0, 0; start < len(document.Content); ordinal++ {
			content := truncateBytesUTF8(document.Content[start:], chunkBytes)
			if len(content)+start < len(document.Content) {
				if split := strings.LastIndexAny(content, "\n。！？"); split >= len(content)/2 {
					_, size := utf8.DecodeRuneInString(content[split:])
					content = content[:split+size]
				}
			}
			end := start + len(content)
			chunks = append(chunks, sourceDocument{
				KnowledgeBaseID: knowledgeBaseID,
				Document: Document{
					ID: document.ID, Title: document.Title, Content: content, SourceURI: document.SourceURI,
					Metadata: document.Metadata, UpdatedAt: document.UpdatedAt,
				},
				Ordinal: ordinal, PositionStart: start, PositionEnd: end,
			})
			start = end
		}
	}
	return chunks
}

func weightedKeywordScore(title, body string, terms []string) float64 {
	var score float64
	for _, term := range terms {
		if count := strings.Count(body, term); count > 0 {
			score += 1 + math.Log(float64(count))
		}
		if strings.Contains(title, term) {
			score += 2
		}
	}
	return score
}

func rerankKnowledgeScore(query string, terms []string, title, content string, fusionScore, titleHits float64) float64 {
	title, content = strings.ToLower(title), strings.ToLower(content)
	matched := 0
	for _, term := range terms {
		if strings.Contains(title, term) || strings.Contains(content, term) {
			matched++
		}
	}
	coverage := float64(matched) / float64(max(1, len(terms)))
	score := fusionScore + coverage*0.01 + minFloat(titleHits, 3)*0.002
	if query != "" && strings.Contains(title, query) {
		score += 0.02
	} else if query != "" && strings.Contains(content, query) {
		score += 0.01
	}
	return score
}

func minFloat(value float64, maximum int) float64 {
	if value > float64(maximum) {
		return float64(maximum)
	}
	return value
}

func knowledgeTerms(query string) []string {
	var terms []string
	seen := make(map[string]bool)
	add := func(term string) {
		if !seen[term] {
			seen[term] = true
			terms = append(terms, term)
		}
	}
	for _, word := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		add(word)
		runes := []rune(word)
		for i := 1; i < len(runes); i++ {
			if unicode.Is(unicode.Han, runes[i-1]) && unicode.Is(unicode.Han, runes[i]) {
				add(string(runes[i-1 : i+1]))
			}
		}
	}
	return terms
}

func truncateBytesUTF8(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit]
}

func matchesKnowledgeMetadata(metadata map[string]any, filters map[string]string) bool {
	for key, expected := range filters {
		value, exists := metadata[key]
		if !exists || fmt.Sprint(value) != expected {
			return false
		}
	}
	return true
}
