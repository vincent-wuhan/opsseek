package skill

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
)

const mcpApplicableObjectPrefix = "mcp·"

// SelectBuiltinSkills uses versioned package metadata, not a resource-to-name
// table. Labels rank candidates; they are not permissions or execution gates.
func (s *Service) SelectBuiltinSkills(ctx context.Context, scopeID string, input engine.SkillSelectionContext) ([]engine.AutomaticSkill, error) {
	items := input.Catalog
	if items == nil {
		var err error
		items, err = s.ListBuiltinSkills(ctx, scopeID, input)
		if err != nil {
			return nil, err
		}
	}
	kinds, err := s.selectionObjects(ctx, input)
	if err != nil {
		return nil, err
	}
	if len(kinds) == 0 {
		return []engine.AutomaticSkill{}, nil
	}
	type candidate struct {
		skill engine.AutomaticSkill
		score int
	}
	candidates := []candidate{}
	for _, item := range items {
		if item.Source == "built-in" && !matchesPurpose(item.Tags, input.Purpose) {
			continue
		}
		score, reason := matchBuiltinSkill(item.ApplicableObjects, item.Tags, item.Description, input, kinds)
		if score == 0 {
			continue
		}
		preload := item.SkillID != "" || len(kinds) == 1 || strings.EqualFold(item.ApplicableObjects, "application")
		for _, tag := range strings.FieldsFunc(item.Tags, func(r rune) bool { return r == ',' || r == '，' }) {
			tag = strings.TrimSpace(tag)
			if tag != "" && tag != "诊断" && tag != "巡检" && tag != "监控" && tag != "报告" && tag != "优化" && tag != "维护" && strings.Contains(strings.ToLower(input.Question), strings.ToLower(tag)) {
				preload = true
			}
		}
		candidates = append(candidates, candidate{engine.AutomaticSkill{SkillID: item.SkillID, Identifier: item.Identifier, VersionID: item.VersionID, Reason: reason, Preload: preload}, score})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].skill.Identifier < candidates[j].skill.Identifier
	})
	result := make([]engine.AutomaticSkill, 0, len(candidates))
	for _, item := range candidates {
		result = append(result, item.skill)
	}
	return result, nil
}

func (s *Service) ListBuiltinSkills(ctx context.Context, scopeID string, input engine.SkillSelectionContext) ([]engine.BuiltinSkillSummary, error) {
	items, err := s.ListSkills(ctx, scopeID)
	if err != nil {
		return nil, err
	}
	objects, err := s.selectionObjects(ctx, input)
	if err != nil {
		return nil, err
	}
	result := []engine.BuiltinSkillSummary{}
	for _, item := range items {
		if item.Status != "active" || item.DefaultVersionID == "" {
			continue
		}
		versionID := input.Versions[item.Name]
		if versionID == "" {
			versionID = item.DefaultVersionID
		}
		version, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return nil, err
		}
		if version.SkillID != item.ID || version.Status != "published" {
			return nil, ErrNotFound
		}
		fm := version.Document.FrontMatter
		applicable := fm.Metadata["objects"]
		if item.Source != "built-in" {
			if !hasExactMCPObject(applicable, objects) || !authorization.CapabilityAllowed(ctx, authorization.SkillExecute, scopeID) {
				continue
			}
		}
		skillID := ""
		if item.Source != "built-in" {
			skillID = item.ID
		}
		tags := normalizeSkillValues(skillMetadataValues(fm.Metadata["tags"]))
		result = append(result, engine.BuiltinSkillSummary{SkillID: skillID, Source: item.Source, Identifier: item.Name, VersionID: version.ID, Description: fm.Description, ApplicableObjects: applicable, Tags: strings.Join(tags, ",")})
	}
	return result, nil
}

func (s *Service) selectionObjects(ctx context.Context, input engine.SkillSelectionContext) (map[string]bool, error) {
	objects := map[string]bool{}
	for _, kind := range input.ObjectKinds {
		if kind = strings.TrimSpace(kind); kind != "" {
			objects[strings.ToLower(kind)] = true
		}
	}
	if len(input.ResourceIDs) == 0 {
		return objects, nil
	}
	if s.resources == nil {
		return nil, fmt.Errorf("resource reader is unavailable for built-in skill selection")
	}
	for _, id := range input.ResourceIDs {
		item, err := s.resources.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := engine.AuthorizeResourceUse(ctx, engine.ContextResource{ID: item.ID, ScopeID: item.ScopeID}); err != nil {
			return nil, err
		}
		objects[strings.ToLower(item.Kind)] = true
		if strings.EqualFold(item.Kind, "MCP") {
			objects[mcpApplicableObjectPrefix+strings.ToLower(item.ID)] = true
		}
		if item.AgentRef == nil || strings.TrimSpace(*item.AgentRef) == "" {
			continue
		}
		server, err := s.resources.Get(ctx, strings.TrimSpace(*item.AgentRef))
		if err != nil {
			return nil, err
		}
		if err := engine.AuthorizeResourceUse(ctx, engine.ContextResource{ID: server.ID, ScopeID: server.ScopeID}); err != nil {
			return nil, err
		}
		if strings.EqualFold(server.Kind, "MCP") {
			objects[mcpApplicableObjectPrefix+strings.ToLower(server.ID)] = true
		}
	}
	return objects, nil
}

func hasExactMCPObject(objects string, available map[string]bool) bool {
	for _, object := range splitApplicableObjects(objects) {
		if strings.HasPrefix(object, mcpApplicableObjectPrefix) && available[object] {
			return true
		}
	}
	return false
}

func splitApplicableObjects(value string) []string {
	return strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return r == ',' || r == '，' || r == ';' || r == '；' || r == ' '
	})
}

func matchBuiltinSkill(objects, usage, description string, input engine.SkillSelectionContext, kinds map[string]bool) (int, string) {
	matched := ""
	for _, object := range splitApplicableObjects(objects) {
		if kinds[object] {
			matched = object
			break
		}
	}
	if matched == "" {
		return 0, ""
	}
	score := 100
	question := strings.ToLower(input.Question)
	for _, tag := range splitApplicableObjects(usage) {
		if strings.Contains(question, tag) {
			score += 30
		}
		if matchesPurpose(tag, input.Purpose) {
			score += 10
		}
	}
	if matched == "application" {
		score += 5
	}
	// Description supplies plain-language relevance without another model call.
	for _, word := range strings.FieldsFunc(strings.ToLower(description), func(r rune) bool { return strings.ContainsRune("，。；、：（） ,;:/", r) }) {
		if len([]rune(word)) >= 2 && strings.Contains(question, word) {
			score += 5
		}
	}
	return score, fmt.Sprintf("适用对象匹配 %s；根据任务用途、问题与技能描述排序", matched)
}

func matchesPurpose(usage string, purpose engine.Purpose) bool {
	if purpose != engine.PurposeDiagnosis && purpose != engine.PurposeInspection {
		return true
	}
	expected := string(purpose)
	if purpose == engine.PurposeDiagnosis {
		expected = "诊断"
	} else {
		expected = "巡检"
	}
	for _, tag := range splitApplicableObjects(usage) {
		if tag == expected || tag == string(purpose) {
			return true
		}
	}
	return false
}
