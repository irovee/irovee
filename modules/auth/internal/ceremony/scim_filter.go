package ceremony

// Strict bounded SCIM 2.0 filter parser.
//
// Only a small conjunction of simple equality clauses is accepted:
//
//	userName eq "..."
//	externalId eq "..."
//	displayName eq "..."
//	id eq "<uuid>"
//	active eq true|false (Users only)
//	clause (and clause)*   // maximum 4 clauses
//
// Attribute names, operators, and grammar are closed allowlists. Values are
// decoded to plain strings and always passed to SQL as bound parameters; no
// raw filter text reaches SQL. Unsupported operators, extra boolean operators,
// unescaped quotes, control characters, oversized input, and malformed
// strings fail closed with a stable scim.invalid_filter error.

import "strings"

const (
	scimFilterFallbackMaxLength = 512
	scimMaxFilterClauses        = 4
)

// SCIMFilter is a parsed strict equality filter conjunction.
type SCIMFilter struct {
	Attribute string
	Value     string
	And       []SCIMFilter
}

// ParseSCIMFilter parses a strict SCIM filter for "user" or "group".
func ParseSCIMFilter(input string, resourceType string, maxLength int) (SCIMFilter, error) {
	resourceType = strings.ToLower(strings.TrimSpace(resourceType))
	switch resourceType {
	case "user", "group":
	default:
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "unsupported scim filter resource type")
	}
	if maxLength <= 0 {
		maxLength = scimFilterFallbackMaxLength
	}
	if len(input) > maxLength {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter exceeds maximum length")
	}
	parser := scimFilterParser{input: input, resourceType: resourceType}
	parser.skipSpace()
	if parser.pos >= len(parser.input) {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter is empty")
	}
	var clauses []SCIMFilter
	for {
		clause, err := parser.parseClause()
		if err != nil {
			return SCIMFilter{}, err
		}
		clauses = append(clauses, clause)
		if len(clauses) > scimMaxFilterClauses {
			return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "tooMany", "filter exceeds maximum clause count")
		}
		parser.skipSpace()
		if parser.pos >= len(parser.input) {
			break
		}
		word := parser.readWord()
		if word == "" || !strings.EqualFold(word, "and") {
			return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "unsupported scim filter syntax")
		}
		parser.skipSpace()
		if parser.pos >= len(parser.input) {
			return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter is incomplete")
		}
	}
	if len(clauses) == 1 {
		return clauses[0], nil
	}
	return SCIMFilter{And: clauses}, nil
}

type scimFilterParser struct {
	input        string
	pos          int
	resourceType string
}

func (p *scimFilterParser) skipSpace() {
	for p.pos < len(p.input) {
		switch p.input[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
		default:
			return
		}
	}
}

func (p *scimFilterParser) readWord() string {
	start := p.pos
	for p.pos < len(p.input) {
		ch := p.input[p.pos]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			p.pos++
			continue
		}
		break
	}
	return p.input[start:p.pos]
}

func (p *scimFilterParser) parseClause() (SCIMFilter, error) {
	start := p.pos
	for p.pos < len(p.input) {
		ch := p.input[p.pos]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '.' || ch == '_' || ch == '-' {
			p.pos++
			continue
		}
		break
	}
	rawAttr := p.input[start:p.pos]
	if rawAttr == "" || len(rawAttr) > 64 {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter attribute is required")
	}
	canonicalAttr, ok := scimAllowedFilterAttribute(p.resourceType, rawAttr)
	if !ok {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter attribute is not supported")
	}
	p.skipSpace()
	op := p.readWord()
	if op == "" || !strings.EqualFold(op, "eq") {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter operator is not supported")
	}
	p.skipSpace()
	if p.pos >= len(p.input) {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter value is required")
	}
	var value string
	if p.input[p.pos] == '"' {
		p.pos++
		parsed, err := p.parseStringValue()
		if err != nil {
			return SCIMFilter{}, err
		}
		value = parsed
	} else if canonicalAttr == "active" {
		value = p.readWord()
		if value == "" {
			return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "active filter value must be true or false")
		}
	} else {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter value must be a quoted string")
	}
	if canonicalAttr == "active" {
		lower := strings.ToLower(value)
		if lower != "true" && lower != "false" {
			return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "active filter value must be true or false")
		}
		value = lower
	}
	if canonicalAttr == "id" && !federationUUIDLike(value) {
		return SCIMFilter{}, scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "id filter value must be a uuid")
	}
	return SCIMFilter{Attribute: canonicalAttr, Value: value}, nil
}

func (p *scimFilterParser) parseStringValue() (string, error) {
	var b strings.Builder
	closed := false
	for p.pos < len(p.input) {
		ch := p.input[p.pos]
		p.pos++
		if ch == '"' {
			closed = true
			break
		}
		if ch == '\\' {
			if p.pos >= len(p.input) {
				return "", scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter string escape is invalid")
			}
			next := p.input[p.pos]
			p.pos++
			if next != '"' && next != '\\' {
				return "", scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter string escape is not supported")
			}
			b.WriteByte(next)
		} else {
			if ch < 0x20 || ch == 0x7f {
				return "", scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter value contains control characters")
			}
			b.WriteByte(ch)
		}
		if b.Len() > 512 {
			return "", scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter value exceeds maximum length")
		}
	}
	if !closed {
		return "", scimErr(SCIMCodeInvalidFilter, 400, "invalidFilter", "filter string literal is not terminated")
	}
	return b.String(), nil
}

func scimAllowedFilterAttribute(resourceType, raw string) (string, bool) {
	switch resourceType {
	case "user":
		switch strings.ToLower(raw) {
		case "username":
			return "userName", true
		case "externalid":
			return "externalId", true
		case "displayname":
			return "displayName", true
		case "id":
			return "id", true
		case "active":
			return "active", true
		}
	case "group":
		switch strings.ToLower(raw) {
		case "displayname":
			return "displayName", true
		case "externalid":
			return "externalId", true
		case "id":
			return "id", true
		}
	}
	return "", false
}
