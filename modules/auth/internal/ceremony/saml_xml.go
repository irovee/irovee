package ceremony

// Strict, bounded XML parsing and exclusive XML canonicalization for the SAML
// adapter. The parser:
//   - rejects DTDs/directives, entity declarations, processing instructions
//     (other than an optional leading XML declaration), comments, and XInclude;
//   - bounds total byte size, nesting depth, element count, attribute count,
//     and duplicate attribute/namespace declarations;
//   - resolves namespace prefixes itself so canonicalization has exact prefix
//     and namespace information;
//   - rejects duplicate ID/Id/id attribute values document-wide, which closes
//     classic XML Signature Wrapping reference ambiguity.

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"sort"
	"strings"
)

const (
	samlXMLNSProtocol  = "urn:oasis:names:tc:SAML:2.0:protocol"
	samlXMLNSAssertion = "urn:oasis:names:tc:SAML:2.0:assertion"
	samlXMLNSDS        = "http://www.w3.org/2000/09/xmldsig#"
	samlXMLNSXML       = "http://www.w3.org/XML/1998/namespace"
	samlXMLNSXMLNS     = "http://www.w3.org/2000/xmlns/"
)

const (
	defaultSAMLXMLMaxBytes     = 1 << 20
	maxSAMLXMLMaxBytes         = 4 << 20
	defaultSAMLXMLMaxDepth     = 64
	defaultSAMLXMLMaxElements  = 4096
	defaultSAMLXMLMaxAttrs     = 128
	samlXMLMaxAttributeValue   = 64 << 10
	samlXMLMaxSimpleTextLength = 256 << 10
)

type samlXMLLimits struct {
	MaxBytes    int
	MaxDepth    int
	MaxElements int
	MaxAttrs    int
}

func normalizeSAMLXMLLimits(in samlXMLLimits) (samlXMLLimits, error) {
	if in.MaxBytes == 0 {
		in.MaxBytes = defaultSAMLXMLMaxBytes
	}
	if in.MaxBytes < 0 || in.MaxBytes > maxSAMLXMLMaxBytes {
		return samlXMLLimits{}, federationErr("federation.misconfigured", "SAML XML size limit is out of bounds")
	}
	if in.MaxDepth == 0 {
		in.MaxDepth = defaultSAMLXMLMaxDepth
	}
	if in.MaxDepth < 0 || in.MaxDepth > 256 {
		return samlXMLLimits{}, federationErr("federation.misconfigured", "SAML XML depth limit is out of bounds")
	}
	if in.MaxElements == 0 {
		in.MaxElements = defaultSAMLXMLMaxElements
	}
	if in.MaxElements < 0 || in.MaxElements > 65536 {
		return samlXMLLimits{}, federationErr("federation.misconfigured", "SAML XML element limit is out of bounds")
	}
	if in.MaxAttrs == 0 {
		in.MaxAttrs = defaultSAMLXMLMaxAttrs
	}
	if in.MaxAttrs < 0 || in.MaxAttrs > 1024 {
		return samlXMLLimits{}, federationErr("federation.misconfigured", "SAML XML attribute limit is out of bounds")
	}
	return in, nil
}

type samlXMLNSDecl struct {
	Prefix string
	URI    string
}

type samlXMLAttr struct {
	Prefix string
	Local  string
	Space  string
	Value  string
}

type samlXMLChild struct {
	Text string
	Elem *samlXMLNode
}

type samlXMLNode struct {
	Prefix   string
	Local    string
	Space    string
	Attrs    []samlXMLAttr
	NSDecls  []samlXMLNSDecl
	Children []samlXMLChild
	Parent   *samlXMLNode
}

type samlXMLDoc struct {
	Root *samlXMLNode
	IDs  map[string]*samlXMLNode
}

type rawElementFrame struct {
	prefix string
	local  string
}

func parseSAMLXML(raw []byte, limits samlXMLLimits) (*samlXMLDoc, error) {
	limits, err := normalizeSAMLXMLLimits(limits)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAML XML document is empty")
	}
	if len(raw) > limits.MaxBytes {
		return nil, federationErr("federation.saml_response_invalid", "SAML XML document exceeds size limit")
	}

	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true
	dec.AutoClose = nil

	doc := &samlXMLDoc{IDs: map[string]*samlXMLNode{}}
	nsStack := []map[string]string{{
		"":    "",
		"xml": samlXMLNSXML,
	}}
	stack := []*samlXMLNode{}
	rawStack := []rawElementFrame{}
	elementCount := 0
	seenAnyToken := false
	xmlDeclSeen := false
	rootClosed := false

	appendText := func(text string) error {
		if len(text) > samlXMLMaxSimpleTextLength {
			return federationErr("federation.saml_response_invalid", "SAML XML text node exceeds size limit")
		}
		if len(stack) == 0 {
			if strings.TrimSpace(text) != "" {
				return federationErr("federation.saml_response_invalid", "SAML XML contains text outside the root element")
			}
			return nil
		}
		parent := stack[len(stack)-1]
		if n := len(parent.Children); n > 0 && parent.Children[n-1].Elem == nil {
			parent.Children[n-1].Text += text
			if len(parent.Children[n-1].Text) > samlXMLMaxSimpleTextLength {
				return federationErr("federation.saml_response_invalid", "SAML XML text node exceeds size limit")
			}
			return nil
		}
		parent.Children = append(parent.Children, samlXMLChild{Text: text})
		return nil
	}

	for {
		tok, tokErr := dec.RawToken()
		if tokErr != nil {
			if errors.Is(tokErr, io.EOF) {
				break
			}
			return nil, federationErr("federation.saml_response_invalid", "SAML XML document is malformed")
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if !seenAnyToken && !xmlDeclSeen && t.Target == "xml" && len(stack) == 0 {
				inst := strings.TrimSpace(string(t.Inst))
				if !strings.HasPrefix(strings.ToLower(inst), "version=") {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML declaration is invalid")
				}
				xmlDeclSeen = true
				seenAnyToken = true
				continue
			}
			return nil, federationErr("federation.saml_response_invalid", "SAML XML processing instructions are rejected")
		case xml.Directive:
			return nil, federationErr("federation.saml_response_invalid", "SAML XML directives and DTDs are rejected")
		case xml.Comment:
			return nil, federationErr("federation.saml_response_invalid", "SAML XML comments are rejected")
		case xml.CharData:
			if rootClosed && strings.TrimSpace(string(t)) != "" {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML contains trailing content")
			}
			if err := appendText(string(t)); err != nil {
				return nil, err
			}
			seenAnyToken = true
		case xml.StartElement:
			if rootClosed {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML contains multiple root elements")
			}
			if len(stack) >= limits.MaxDepth {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML exceeds depth limit")
			}
			elementCount++
			if elementCount > limits.MaxElements {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML exceeds element limit")
			}
			if len(t.Attr) > limits.MaxAttrs {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML exceeds attribute limit")
			}
			if len(t.Name.Local) == 0 || strings.Contains(t.Name.Local, ":") {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML element name is invalid")
			}
			if len(t.Attr) > 0 {
				for _, a := range t.Attr {
					if len(a.Value) > samlXMLMaxAttributeValue {
						return nil, federationErr("federation.saml_response_invalid", "SAML XML attribute value exceeds size limit")
					}
				}
			}
			// Namespace declarations are resolved before element/attribute
			// names on the same start tag (as required by XML Namespaces).
			nextNS := make(map[string]string, len(nsStack[len(nsStack)-1])+2)
			for k, v := range nsStack[len(nsStack)-1] {
				nextNS[k] = v
			}
			decls := make([]samlXMLNSDecl, 0, 2)
			seenDecl := map[string]bool{}
			for _, a := range t.Attr {
				prefix := ""
				value := a.Value
				switch {
				case a.Name.Space == "" && a.Name.Local == "xmlns":
					prefix = ""
				case a.Name.Space == "xmlns":
					prefix = a.Name.Local
				default:
					continue
				}
				if seenDecl[prefix] {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML contains duplicate namespace declarations")
				}
				seenDecl[prefix] = true
				if prefix == "xmlns" || strings.Contains(prefix, ":") {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML namespace prefix is invalid")
				}
				if prefix == "xml" && value != samlXMLNSXML {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML xml prefix binding is invalid")
				}
				if prefix == "xmlns" {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML xmlns prefix binding is invalid")
				}
				if prefix != "" && value == "" {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML cannot undeclare a prefixed namespace")
				}
				nextNS[prefix] = value
				decls = append(decls, samlXMLNSDecl{Prefix: prefix, URI: value})
			}
			elemPrefix := t.Name.Space
			elemSpace, ok := resolveSAMLXMLPrefix(nextNS, elemPrefix, t.Name.Local)
			if !ok {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML element namespace prefix is unbound")
			}
			node := &samlXMLNode{
				Prefix:  elemPrefix,
				Local:   t.Name.Local,
				Space:   elemSpace,
				NSDecls: decls,
			}
			if len(stack) > 0 {
				node.Parent = stack[len(stack)-1]
			}
			seenRawAttr := map[string]bool{}
			seenExpandedAttr := map[string]bool{}
			for _, a := range t.Attr {
				if (a.Name.Space == "" && a.Name.Local == "xmlns") || a.Name.Space == "xmlns" {
					continue
				}
				if a.Name.Local == "" || strings.Contains(a.Name.Local, ":") {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML attribute name is invalid")
				}
				if a.Name.Local == "xmlns" || strings.HasPrefix(a.Name.Space, "xmlns:") || a.Name.Space == "xmlns" {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML attribute namespace declaration is malformed")
				}
				rawKey := a.Name.Space + ":" + a.Name.Local
				if seenRawAttr[rawKey] {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML contains duplicate attributes")
				}
				seenRawAttr[rawKey] = true
				attrPrefix := a.Name.Space
				attrSpace := ""
				if attrPrefix != "" {
					var attrOK bool
					attrSpace, attrOK = resolveSAMLXMLPrefix(nextNS, attrPrefix, a.Name.Local)
					if !attrOK {
						return nil, federationErr("federation.saml_response_invalid", "SAML XML attribute namespace prefix is unbound")
					}
				}
				expKey := attrSpace + "\x00" + a.Name.Local
				if seenExpandedAttr[expKey] {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML contains duplicate expanded attributes")
				}
				seenExpandedAttr[expKey] = true
				if a.Name.Local == "ID" || a.Name.Local == "Id" || a.Name.Local == "id" ||
					(attrSpace == samlXMLNSXML && a.Name.Local == "id") {
					idValue := a.Value
					if strings.TrimSpace(idValue) == "" {
						return nil, federationErr("federation.saml_response_invalid", "SAML XML contains an empty ID attribute")
					}
					if _, exists := doc.IDs[idValue]; exists {
						return nil, federationErr("federation.saml_response_invalid", "SAML XML contains duplicate ID attribute values")
					}
					doc.IDs[idValue] = node
				}
				node.Attrs = append(node.Attrs, samlXMLAttr{
					Prefix: attrPrefix,
					Local:  a.Name.Local,
					Space:  attrSpace,
					Value:  a.Value,
				})
			}
			if len(stack) == 0 {
				if doc.Root != nil {
					return nil, federationErr("federation.saml_response_invalid", "SAML XML contains multiple root elements")
				}
				doc.Root = node
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, samlXMLChild{Elem: node})
			}
			stack = append(stack, node)
			rawStack = append(rawStack, rawElementFrame{prefix: elemPrefix, local: t.Name.Local})
			nsStack = append(nsStack, nextNS)
			seenAnyToken = true
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML has an unexpected closing element")
			}
			frame := rawStack[len(rawStack)-1]
			if t.Name.Local != frame.local || t.Name.Space != frame.prefix {
				return nil, federationErr("federation.saml_response_invalid", "SAML XML element tags are mismatched")
			}
			stack = stack[:len(stack)-1]
			rawStack = rawStack[:len(rawStack)-1]
			nsStack = nsStack[:len(nsStack)-1]
			if len(stack) == 0 {
				rootClosed = true
			}
			seenAnyToken = true
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML XML token is not supported")
		}
	}
	if doc.Root == nil || !rootClosed || len(stack) != 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAML XML document is incomplete")
	}
	return doc, nil
}

func resolveSAMLXMLPrefix(ns map[string]string, prefix, local string) (string, bool) {
	if prefix == "xmlns" {
		return "", false
	}
	if prefix == "" {
		uri, ok := ns[""]
		return uri, ok
	}
	if prefix == "xml" {
		return samlXMLNSXML, true
	}
	if strings.Contains(prefix, ":") || local == "" {
		return "", false
	}
	uri, ok := ns[prefix]
	if !ok || uri == "" {
		return "", false
	}
	return uri, true
}

func (n *samlXMLNode) childElements() []*samlXMLNode {
	if n == nil {
		return nil
	}
	out := make([]*samlXMLNode, 0, len(n.Children))
	for _, c := range n.Children {
		if c.Elem != nil {
			out = append(out, c.Elem)
		}
	}
	return out
}

func (n *samlXMLNode) directChildren(space, local string) []*samlXMLNode {
	if n == nil {
		return nil
	}
	var out []*samlXMLNode
	for _, c := range n.Children {
		if c.Elem != nil && c.Elem.Local == local && c.Elem.Space == space {
			out = append(out, c.Elem)
		}
	}
	return out
}

func (n *samlXMLNode) attr(local string) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, a := range n.Attrs {
		if a.Space == "" && a.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (n *samlXMLNode) text() (string, error) {
	if n == nil {
		return "", errors.New("node is nil")
	}
	var buf strings.Builder
	for _, c := range n.Children {
		if c.Elem != nil {
			return "", errors.New("element has nested elements")
		}
		buf.WriteString(c.Text)
	}
	return buf.String(), nil
}

func (n *samlXMLNode) trimmedText() (string, error) {
	text, err := n.text()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(text), nil
}

func (n *samlXMLNode) hasElementChildren() bool {
	if n == nil {
		return false
	}
	for _, c := range n.Children {
		if c.Elem != nil {
			return true
		}
	}
	return false
}

func (n *samlXMLNode) hasNonWhitespaceText() bool {
	if n == nil {
		return false
	}
	for _, c := range n.Children {
		if c.Elem == nil && strings.TrimSpace(c.Text) != "" {
			return true
		}
	}
	return false
}

// canonicalizeSAMLExclusive renders the node subtree using Exclusive XML
// Canonicalization 1.0 without comments, optionally omitting one removed
// child element (the enveloped ds:Signature element).
func canonicalizeSAMLExclusive(root *samlXMLNode, removed *samlXMLNode) []byte {
	var buf bytes.Buffer
	writeSAMLExclusiveNode(&buf, root, removed, map[string]string{})
	return buf.Bytes()
}

func writeSAMLExclusiveNode(buf *bytes.Buffer, node *samlXMLNode, removed *samlXMLNode, rendered map[string]string) {
	if node == nil {
		return
	}
	needed := map[string]string{}
	elemPrefix := node.Prefix
	needed[elemPrefix] = node.Space
	if elemPrefix == "" && node.Space == "" && rendered[""] != "" {
		needed[""] = ""
	}
	for _, a := range node.Attrs {
		if a.Prefix == "" || a.Prefix == "xml" {
			continue
		}
		needed[a.Prefix] = a.Space
	}
	prefixes := make([]string, 0, len(needed))
	for prefix := range needed {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)
	nextRendered := make(map[string]string, len(rendered)+len(prefixes))
	for k, v := range rendered {
		nextRendered[k] = v
	}
	var decls bytes.Buffer
	for _, prefix := range prefixes {
		uri := needed[prefix]
		if prefix == "xml" {
			continue
		}
		current, ok := nextRendered[prefix]
		if ok && current == uri {
			continue
		}
		if !ok && uri == "" && prefix == "" {
			// No default namespace declaration to emit.
			continue
		}
		if prefix == "" {
			decls.WriteString(` xmlns="`)
		} else {
			decls.WriteString(" xmlns:")
			decls.WriteString(prefix)
			decls.WriteString(`="`)
		}
		writeSAMLCanonEscapedAttr(&decls, uri)
		decls.WriteString(`"`)
		nextRendered[prefix] = uri
	}
	buf.WriteByte('<')
	if node.Prefix != "" {
		buf.WriteString(node.Prefix)
		buf.WriteByte(':')
	}
	buf.WriteString(node.Local)
	buf.WriteString(decls.String())

	attrs := make([]samlXMLAttr, len(node.Attrs))
	copy(attrs, node.Attrs)
	sort.SliceStable(attrs, func(i, j int) bool {
		if attrs[i].Space != attrs[j].Space {
			return attrs[i].Space < attrs[j].Space
		}
		if attrs[i].Local != attrs[j].Local {
			return attrs[i].Local < attrs[j].Local
		}
		return attrs[i].Prefix < attrs[j].Prefix
	})
	for _, a := range attrs {
		buf.WriteByte(' ')
		if a.Prefix != "" {
			buf.WriteString(a.Prefix)
			buf.WriteByte(':')
		}
		buf.WriteString(a.Local)
		buf.WriteString(`="`)
		writeSAMLCanonEscapedAttr(buf, a.Value)
		buf.WriteByte('"')
	}
	buf.WriteByte('>')
	for _, c := range node.Children {
		if c.Elem != nil {
			if c.Elem == removed {
				continue
			}
			writeSAMLExclusiveNode(buf, c.Elem, removed, nextRendered)
			continue
		}
		writeSAMLCanonEscapedText(buf, c.Text)
	}
	buf.WriteString(`</`)
	if node.Prefix != "" {
		buf.WriteString(node.Prefix)
		buf.WriteByte(':')
	}
	buf.WriteString(node.Local)
	buf.WriteByte('>')
}

func writeSAMLCanonEscapedText(buf *bytes.Buffer, value string) {
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		case '\r':
			buf.WriteString("&#xD;")
		default:
			buf.WriteByte(value[i])
		}
	}
}

func writeSAMLCanonEscapedAttr(buf *bytes.Buffer, value string) {
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '&':
			buf.WriteString("&amp;")
		case '<':
			buf.WriteString("&lt;")
		case '"':
			buf.WriteString("&quot;")
		case '\t':
			buf.WriteString("&#x9;")
		case '\n':
			buf.WriteString("&#xA;")
		case '\r':
			buf.WriteString("&#xD;")
		default:
			buf.WriteByte(value[i])
		}
	}
}

func writeSAMLXMLEscapedText(buf *bytes.Buffer, value string) {
	writeSAMLCanonEscapedText(buf, value)
}

func writeSAMLXMLEscapedAttr(buf *bytes.Buffer, value string) {
	writeSAMLCanonEscapedAttr(buf, value)
}
