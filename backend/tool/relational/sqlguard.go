package relational

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type SQLDialect string

const (
	PostgreSQL SQLDialect = "postgresql"
	MySQL      SQLDialect = "mysql"
	Oracle     SQLDialect = "oracle"
)

// sqlPart distinguishes syntax from literals and delimited identifiers. Groups
// preserve query/CTE boundaries instead of treating every '(' as a function.
type sqlPart struct {
	text     string
	kind     byte // w: word, i: quoted identifier, s: literal, n: number, p: punctuation, g: group
	children []sqlPart
}

func (p sqlPart) word(s string) bool { return p.kind == 'w' && p.text == s }

// shortcut: this guard recognizes read-only structures, not the full SQL grammar;
// use a dialect AST parser when supporting procedures or custom SQL extensions.
// Unknown calls fail closed; database privileges remain required.
func guardReadQuery(query string, dialect SQLDialect) (string, error) {
	if dialect != PostgreSQL && dialect != MySQL && dialect != Oracle {
		return "", fmt.Errorf("unsupported SQL dialect %q", dialect)
	}
	parts, end, err := lexSQL(query, dialect)
	if err != nil {
		return "", err
	}
	pos := 0
	parts, err = groupSQL(parts, &pos, 0)
	if err != nil {
		return "", err
	}
	if err := readQuery(parts, dialect); err != nil {
		return "", err
	}
	return strings.TrimSpace(query[:end]), nil
}

func lexSQL(q string, dialect SQLDialect) ([]sqlPart, int, error) {
	var out []sqlPart
	end := len(q)
	terminated := false
	for i := 0; i < len(q); {
		c := q[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			i++
			continue
		}
		if strings.HasPrefix(q[i:], "--") && (dialect != MySQL || i+2 == len(q) || q[i+2] <= ' ') || c == '#' && dialect == MySQL {
			for i < len(q) && q[i] != '\n' && q[i] != '\r' {
				i++
			}
			continue
		}
		if strings.HasPrefix(q[i:], "/*") {
			if strings.HasPrefix(q[i:], "/*!") || strings.HasPrefix(strings.ToUpper(q[i:]), "/*M!") {
				return nil, 0, fmt.Errorf("executable SQL comments are not allowed")
			}
			j := strings.Index(q[i+2:], "*/")
			if j < 0 || strings.Contains(q[i+2:i+2+j], "/*") {
				return nil, 0, fmt.Errorf("unterminated or nested SQL comment")
			}
			i += j + 4
			continue
		}
		if terminated {
			return nil, 0, fmt.Errorf("only one SQL statement is allowed")
		}
		if c == ';' {
			terminated = true
			end = i
			i++
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' && dialect != MySQL {
				return nil, 0, fmt.Errorf("backtick identifiers require MySQL")
			}
			quote, start := c, i
			i++
			closed := false
			for i < len(q) {
				if q[i] == '\\' {
					return nil, 0, fmt.Errorf("backslash-escaped SQL quotes are not supported; use standard doubled quotes")
				}
				if q[i] == quote {
					i++
					if i < len(q) && q[i] == quote {
						i++
						continue
					}
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, 0, fmt.Errorf("unterminated SQL quote")
			}
			kind := byte('i')
			if quote == '\'' {
				kind = 's'
			}
			out = append(out, sqlPart{kind: kind, text: strings.ReplaceAll(q[start+1:i-1], string([]byte{quote, quote}), string(quote))})
			continue
		}
		if c == '$' && dialect == PostgreSQL {
			j := i + 1
			for j < len(q) && (q[j] == '_' || q[j] >= 'a' && q[j] <= 'z' || q[j] >= 'A' && q[j] <= 'Z' || j > i+1 && q[j] >= '0' && q[j] <= '9') {
				j++
			}
			if j < len(q) && q[j] == '$' {
				delim := q[i : j+1]
				close := strings.Index(q[j+1:], delim)
				if close < 0 {
					return nil, 0, fmt.Errorf("unterminated dollar-quoted literal")
				}
				out = append(out, sqlPart{kind: 's'})
				i = j + 1 + close + len(delim)
				continue
			}
			return nil, 0, fmt.Errorf("unbound SQL parameter")
		}
		r, size := utf8.DecodeRuneInString(q[i:])
		if r == '_' || unicode.IsLetter(r) {
			start := i
			i += size
			for i < len(q) {
				r, size = utf8.DecodeRuneInString(q[i:])
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' && !(r == '#' && dialect == Oracle) {
					break
				}
				i += size
			}
			word := strings.ToUpper(q[start:i])
			if i < len(q) && q[i] == '\'' && (word == "E" || word == "Q" || strings.HasPrefix(word, "_")) {
				return nil, 0, fmt.Errorf("nonstandard SQL literal prefix is not supported")
			}
			out = append(out, sqlPart{kind: 'w', text: word})
			continue
		}
		if c >= '0' && c <= '9' {
			start := i
			for i < len(q) && (q[i] >= '0' && q[i] <= '9' || q[i] == '.') {
				i++
			}
			out = append(out, sqlPart{kind: 'n', text: q[start:i]})
			continue
		}
		if strings.ContainsRune("(),.*+-/%=<>!|&^~:[]?", rune(c)) {
			if strings.HasPrefix(q[i:], "::") {
				out = append(out, sqlPart{kind: 'p', text: "::"})
				i += 2
				continue
			}
			out = append(out, sqlPart{kind: 'p', text: string(c)})
			i++
			continue
		}
		return nil, 0, fmt.Errorf("unsupported SQL character")
	}
	return out, end, nil
}

func groupSQL(tokens []sqlPart, pos *int, depth int) ([]sqlPart, error) {
	if depth > 100 {
		return nil, fmt.Errorf("SQL nesting exceeds 100 levels")
	}
	var parts []sqlPart
	for *pos < len(tokens) {
		t := tokens[*pos]
		*pos++
		if t.text == ")" && t.kind == 'p' {
			if depth == 0 {
				return nil, fmt.Errorf("unmatched SQL parenthesis")
			}
			return parts, nil
		}
		if t.text == "(" && t.kind == 'p' {
			children, err := groupSQL(tokens, pos, depth+1)
			if err != nil {
				return nil, err
			}
			parts = append(parts, sqlPart{kind: 'g', children: children})
		} else {
			parts = append(parts, t)
		}
	}
	if depth > 0 {
		return nil, fmt.Errorf("unclosed SQL parenthesis")
	}
	return parts, nil
}

func readQuery(parts []sqlPart, dialect SQLDialect) error {
	if len(parts) == 0 {
		return fmt.Errorf("query is required")
	}
	if parts[0].word("SHOW") {
		return readShow(parts, dialect)
	}
	return readSelect(parts, dialect)
}

func readShow(parts []sqlPart, dialect SQLDialect) error {
	if dialect == PostgreSQL && len(parts) == 2 && (parts[1].kind == 'w' || parts[1].kind == 'i') {
		return nil
	}
	if dialect == MySQL {
		i := 1
		if i < len(parts) && (parts[i].word("GLOBAL") || parts[i].word("SESSION")) {
			i++
		}
		if i < len(parts) && (parts[i].word("VARIABLES") || parts[i].word("STATUS")) {
			i++
			if i == len(parts) || i+2 == len(parts) && parts[i].word("LIKE") && parts[i+1].kind == 's' {
				return nil
			}
		}
	}
	return fmt.Errorf("unsupported SHOW form; use a fixed metadata tool")
}

func readSelect(parts []sqlPart, dialect SQLDialect) error {
	if len(parts) == 0 {
		return fmt.Errorf("expected SELECT query")
	}
	if parts[0].word("WITH") {
		i := 1
		if i < len(parts) && parts[i].word("RECURSIVE") {
			i++
		}
		for {
			if i >= len(parts) || parts[i].kind != 'w' && parts[i].kind != 'i' {
				return fmt.Errorf("expected CTE name")
			}
			i++
			if i < len(parts) && parts[i].kind == 'g' {
				for j, c := range parts[i].children {
					if j%2 == 0 && c.kind != 'w' && c.kind != 'i' || j%2 == 1 && c.text != "," {
						return fmt.Errorf("invalid CTE column list")
					}
				}
				i++
			}
			if i >= len(parts) || !parts[i].word("AS") {
				return fmt.Errorf("expected AS in CTE")
			}
			i++
			if i < len(parts) && parts[i].word("NOT") {
				i++
			}
			if i < len(parts) && parts[i].word("MATERIALIZED") {
				i++
			}
			if i >= len(parts) || parts[i].kind != 'g' {
				return fmt.Errorf("expected CTE query")
			}
			if err := readSelect(parts[i].children, dialect); err != nil {
				return err
			}
			i++
			if i < len(parts) && parts[i].text == "," {
				i++
				continue
			}
			return readSelect(parts[i:], dialect)
		}
	}
	if !parts[0].word("SELECT") {
		return fmt.Errorf("only SELECT or read-only WITH queries are allowed")
	}
	return readExpressions(parts, dialect)
}

const readFunctions = "COUNT SUM AVG MIN MAX ABS ROUND FLOOR CEIL CEILING MOD POWER SQRT LOWER UPPER LENGTH CHAR_LENGTH OCTET_LENGTH TRIM LTRIM RTRIM SUBSTR SUBSTRING CONCAT CONCAT_WS REPLACE COALESCE NULLIF GREATEST LEAST NOW CURRENT_DATE CURRENT_TIMESTAMP DATE_TRUNC DATE_PART EXTRACT TO_CHAR TO_DATE TO_TIMESTAMP DATE_FORMAT DATEDIFF TIMESTAMPDIFF IFNULL NVL DECODE ROW_NUMBER RANK DENSE_RANK LAG LEAD FIRST_VALUE LAST_VALUE STRING_AGG ARRAY_AGG JSON_AGG JSONB_AGG JSON_BUILD_OBJECT JSONB_BUILD_OBJECT JSON_EXTRACT JSON_UNQUOTE CAST GROUP_CONCAT PERCENTILE_CONT PERCENTILE_DISC STDDEV STDDEV_POP STDDEV_SAMP VAR_POP VAR_SAMP VARIANCE GROUPING ROLLUP CUBE JSON_VALUE JSON_QUERY JSON_ARRAYAGG REGEXP_REPLACE REGEXP_SUBSTR REGEXP_LIKE DATE_ADD DATE_SUB DATEADD ISNULL IIF ARRAY"
const postgresReadFunctions = "PG_DATABASE_SIZE PG_TOTAL_RELATION_SIZE PG_RELATION_SIZE PG_SIZE_PRETTY PG_BACKEND_PID PG_BLOCKING_PIDS PG_POSTMASTER_START_TIME PG_IS_IN_RECOVERY PG_CURRENT_WAL_LSN PG_LAST_WAL_REPLAY_LSN PG_WAL_LSN_DIFF CURRENT_DATABASE CURRENT_SCHEMA VERSION"
const mysqlReadFunctions = "DATABASE VERSION CONNECTION_ID"
const oracleReadFunctions = "SYS_CONTEXT"
const readTypes = "SMALLINT INTEGER INT INT2 INT4 INT8 BIGINT DECIMAL NUMERIC REAL FLOAT FLOAT4 FLOAT8 DOUBLE PRECISION BOOLEAN BOOL CHAR CHARACTER VARCHAR VARCHAR2 NVARCHAR NVARCHAR2 TEXT STRING BYTEA BINARY VARBINARY DATE TIME TIMESTAMP TIMESTAMPTZ INTERVAL JSON JSONB UUID NUMBER BINARY_FLOAT BINARY_DOUBLE SIGNED UNSIGNED"

func wordIn(list, word string) bool { return strings.Contains(" "+list+" ", " "+word+" ") }

func safeFunction(name string, dialect SQLDialect) bool {
	return wordIn(readFunctions, name) || dialect == PostgreSQL && wordIn(postgresReadFunctions, name) || dialect == MySQL && wordIn(mysqlReadFunctions, name) || dialect == Oracle && wordIn(oracleReadFunctions, name)
}

func readExpressions(parts []sqlPart, dialect SQLDialect) error {
	for i, p := range parts {
		if p.kind == 'g' {
			if len(p.children) > 0 && (p.children[0].word("SELECT") || p.children[0].word("WITH")) {
				if err := readSelect(p.children, dialect); err != nil {
					return err
				}
			} else if err := readExpressions(p.children, dialect); err != nil {
				return err
			}
			continue
		}
		if p.kind == 'p' && p.text == "::" {
			if dialect != PostgreSQL || i+1 >= len(parts) || !safeCastType(parts[i+1], dialect) || i+2 < len(parts) && parts[i+2].text == "." {
				return fmt.Errorf("only built-in PostgreSQL cast types are allowed")
			}
		}
		if p.kind != 'w' && p.kind != 'i' {
			continue
		}
		name := strings.ToUpper(p.text)
		if i+1 < len(parts) && parts[i+1].kind == 's' {
			// Type-literal casts can invoke a user-defined type's input function.
			syntax := p.kind == 'w' && wordIn("SELECT DISTINCT ALL WHEN THEN ELSE LIKE ILIKE SIMILAR ESCAPE IS NOT AND OR FROM WHERE HAVING AT ZONE AS BOTH LEADING TRAILING", name)
			if !syntax && (!safeCastType(p, dialect) || i > 0 && parts[i-1].text == ".") {
				return fmt.Errorf("only built-in typed literals are allowed")
			}
		}
		if p.word("U") && i+1 < len(parts) && parts[i+1].text == "&" {
			return fmt.Errorf("Unicode escape SQL literals are not supported")
		}
		call := i+1 < len(parts) && parts[i+1].kind == 'g'
		if p.kind == 'w' && wordIn("ALTER ANALYZE CALL COPY CREATE DELETE DO DROP EXEC EXECUTE GRANT HANDLER INSERT INTO LOAD LOCK MERGE PREPARE REFRESH REVOKE SET SHOW TRUNCATE UPDATE UPSERT USE VACUUM OPERATOR", name) || name == "NEXTVAL" || p.word("NEXT") && i+1 < len(parts) && parts[i+1].word("VALUE") {
			return fmt.Errorf("query contains prohibited operation %s", name)
		}
		if p.word("REPLACE") && !call {
			return fmt.Errorf("REPLACE statements are not allowed")
		}
		if p.word("FOR") {
			for j := i + 1; j < len(parts) && j <= i+3; j++ {
				if parts[j].word("SHARE") {
					return fmt.Errorf("locking SELECT queries are not allowed")
				}
			}
		}
		if !call {
			continue
		}
		qualified := i > 0 && parts[i-1].text == "."
		if qualified {
			if i < 2 || i > 2 && parts[i-3].text == "." {
				return fmt.Errorf("unsupported function qualifier")
			}
			schema := parts[i-2]
			trusted := dialect == PostgreSQL && (schema.word("PG_CATALOG") || schema.kind == 'i' && schema.text == "pg_catalog") || dialect == Oracle && (schema.word("SYS") || schema.kind == 'i' && schema.text == "SYS")
			if !trusted {
				return fmt.Errorf("only trusted system-qualified functions are allowed")
			}
		} else if p.kind == 'w' && wordIn("AS IN EXISTS OVER FILTER SELECT FROM WHERE AND OR NOT ON HAVING WHEN THEN ELSE BY GROUP USING UNION INTERSECT EXCEPT ALL DISTINCT JOIN LATERAL VALUES", name) {
			continue
		}
		if p.kind == 'i' && dialect == PostgreSQL && p.text != strings.ToLower(p.text) {
			return fmt.Errorf("quoted function name is not an approved PostgreSQL built-in")
		}
		if p.kind == 'i' && dialect == Oracle && p.text != strings.ToUpper(p.text) {
			return fmt.Errorf("quoted function name is not an approved Oracle built-in")
		}
		isType := i > 0 && (parts[i-1].word("AS") || parts[i-1].text == "::") && safeCastType(p, dialect)
		if !safeFunction(name, dialect) && !isType {
			return fmt.Errorf("function %s is not an approved read-only built-in", name)
		}
		if name == "CAST" {
			children := parts[i+1].children
			found := false
			for j, c := range children {
				if c.word("AS") {
					found = true
					if j+1 >= len(children) || !safeCastType(children[j+1], dialect) || j+2 < len(children) && children[j+2].text == "." {
						return fmt.Errorf("only built-in cast types are allowed")
					}
				}
			}
			if !found {
				return fmt.Errorf("CAST requires a built-in type")
			}
		}
	}
	return nil
}

func safeCastType(p sqlPart, dialect SQLDialect) bool {
	if p.kind == 'i' {
		if dialect == PostgreSQL && p.text != strings.ToLower(p.text) || dialect == Oracle && p.text != strings.ToUpper(p.text) {
			return false
		}
	} else if p.kind != 'w' {
		return false
	}
	return wordIn(readTypes, strings.ToUpper(p.text))
}
