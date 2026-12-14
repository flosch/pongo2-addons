package pongo2addons

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/flosch/pongo2/v8"
)

// isSentenceTerminator reports whether r can end a sentence.
func isSentenceTerminator(r rune) bool {
	return r == '.' || r == '!' || r == '?' || r == '…'
}

// isClosingPunct reports whether r can follow a sentence terminator within
// the sentence, like a closing quote or bracket.
func isClosingPunct(r rune) bool {
	return r == '"' || r == '\'' || unicode.In(r, unicode.Pe, unicode.Pf)
}

// sentenceCounter counts sentences across consecutive text segments.
//
// A sentence ends at a run of terminators followed by whitespace or the end
// of a segment, or at a line break if newlineEnds is set, and counts only if
// it contains a letter or digit. A terminator followed by anything else,
// like the dot in "4.50", does not end a sentence.
type sentenceCounter struct {
	newlineEnds bool
	count       int
	hasContent  bool
}

// scan reads segment until max sentences have ended and returns the offset
// right after the last of them, or len(segment) if fewer sentences ended.
func (c *sentenceCounter) scan(segment string, limit int) (end int, done bool) {
	for i := 0; i < len(segment); {
		r, size := utf8.DecodeRuneInString(segment[i:])
		switch {
		case r == '\n' && c.newlineEnds:
			if c.endSentence() && c.count >= limit {
				return i, true
			}
			i += size
		case isSentenceTerminator(r):
			j := i + size
			for j < len(segment) {
				next, nextSize := utf8.DecodeRuneInString(segment[j:])
				if !isSentenceTerminator(next) && !isClosingPunct(next) {
					break
				}
				j += nextSize
			}
			if j < len(segment) {
				next, _ := utf8.DecodeRuneInString(segment[j:])
				if !unicode.IsSpace(next) {
					i = j
					continue
				}
			}
			if c.endSentence() && c.count >= limit {
				return j, true
			}
			i = j
		default:
			if isWordRune(r) {
				c.hasContent = true
			}
			i += size
		}
	}
	return len(segment), false
}

// endSentence counts the current sentence if it has content and reports
// whether it did.
func (c *sentenceCounter) endSentence() bool {
	if !c.hasContent {
		return false
	}
	c.hasContent = false
	c.count++
	return true
}

// filterTruncatesentences returns the first n sentences of the input text,
// where line breaks end sentences too.
func filterTruncatesentences(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	limit := param.Integer()
	if limit <= 0 {
		return pongo2.AsValue(""), nil
	}
	text := strings.TrimSpace(in.String())
	counter := sentenceCounter{newlineEnds: true}
	end, _ := counter.scan(text, limit)
	return pongo2.AsValue(strings.TrimSpace(text[:end])), nil
}

// filterTruncatesentencesHTML returns the first n sentences of the input
// HTML and closes the tags left open by the cut. The output is not marked
// safe; apply the safe filter afterwards for trusted HTML.
func filterTruncatesentencesHTML(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	limit := param.Integer()
	if limit <= 0 {
		return pongo2.AsValue(""), nil
	}
	return pongo2.AsValue(truncateSentencesHTML(in.String(), limit)), nil
}

// voidElements are the HTML elements that have no end tag.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"source": true, "track": true, "wbr": true,
}

// rawTextElements are the HTML elements whose content is not text to count.
var rawTextElements = map[string]bool{"script": true, "style": true}

// siblingClosedElements are the HTML elements that the start tag of another
// element of the same name closes, as in <li>One<li>Two.
var siblingClosedElements = map[string]bool{
	"dd": true, "dt": true, "li": true, "option": true, "p": true,
	"td": true, "th": true, "tr": true,
}

// isWordRune reports whether r makes a sentence count.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// truncateSentencesHTML cuts html after limit sentences of its text and
// closes the elements open at the cut; it returns html unchanged if no text
// follows the cut.
func truncateSentencesHTML(html string, limit int) string {
	var out strings.Builder
	var open []string
	var counter sentenceCounter
	truncated, done := "", false

	for i := 0; i < len(html); {
		if html[i] == '<' {
			if t, ok := scanTag(html, i); ok {
				out.WriteString(html[i:t.end])
				i = t.end
				switch {
				case t.name == "":
					// Comment, doctype or processing instruction.
				case t.closing:
					open = closeElement(open, t.name)
				case rawTextElements[t.name]:
					end := rawTextEnd(html, i, t.name)
					out.WriteString(html[i:end])
					i = end
				case t.selfClosing || voidElements[t.name]:
				default:
					if siblingClosedElements[t.name] && len(open) > 0 && open[len(open)-1] == t.name {
						open = open[:len(open)-1]
					}
					open = append(open, t.name)
				}
				continue
			}
		}

		next := len(html)
		if k := strings.IndexByte(html[i+1:], '<'); k >= 0 {
			next = i + 1 + k
		}
		text := html[i:next]
		if !done {
			var end int
			end, done = counter.scan(text, limit)
			out.WriteString(text[:end])
			if done {
				for _, name := range slices.Backward(open) {
					out.WriteString("</")
					out.WriteString(name)
					out.WriteByte('>')
				}
				truncated = out.String()
				text = text[end:]
			}
		}
		if done && strings.ContainsFunc(text, isWordRune) {
			return truncated
		}
		i = next
	}
	return html
}

// htmlTag describes a tag found by scanTag.
type htmlTag struct {
	end         int
	name        string
	closing     bool
	selfClosing bool
}

// scanTag reads the tag, comment or declaration starting at html[start],
// which must be '<', and reports false if the '<' starts plain text.
func scanTag(html string, start int) (htmlTag, bool) {
	rest := html[start:]
	if strings.HasPrefix(rest, "<!--") {
		if k := strings.Index(rest[4:], "-->"); k >= 0 {
			return htmlTag{end: start + 4 + k + 3}, true
		}
		return htmlTag{end: len(html)}, true
	}
	if strings.HasPrefix(rest, "<!") || strings.HasPrefix(rest, "<?") {
		if k := strings.IndexByte(rest, '>'); k >= 0 {
			return htmlTag{end: start + k + 1}, true
		}
		return htmlTag{end: len(html)}, true
	}

	t := htmlTag{}
	i := start + 1
	if i < len(html) && html[i] == '/' {
		t.closing = true
		i++
	}
	nameStart := i
	for i < len(html) && isTagNameByte(html[i], i == nameStart) {
		i++
	}
	if i == nameStart {
		return htmlTag{}, false
	}
	t.name = strings.ToLower(html[nameStart:i])

	// Skip attributes. Quotes only delimit values that follow '=', and a '/'
	// at the end of an unquoted value belongs to the value, as in <a href=/>.
	var quote byte
	afterEquals, unquotedValue := false, false
	for ; i < len(html); i++ {
		c := html[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch {
		case c == '>':
			t.end = i + 1
			t.selfClosing = html[i-1] == '/' && !unquotedValue
			return t, true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f':
			unquotedValue = false
		case c == '=' && !unquotedValue:
			afterEquals = true
		case afterEquals && (c == '"' || c == '\''):
			quote = c
			afterEquals = false
		case afterEquals:
			unquotedValue = true
			afterEquals = false
		}
	}
	t.end = len(html)
	return t, true
}

// isTagNameByte reports whether c can be part of a tag name; names must
// start with an ASCII letter.
func isTagNameByte(c byte, first bool) bool {
	if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' {
		return true
	}
	return !first && ('0' <= c && c <= '9' || c == '-' || c == ':')
}

// closeElement removes name and every element opened after it from open,
// like an end tag does in HTML; unknown names leave open unchanged.
func closeElement(open []string, name string) []string {
	for k, openName := range slices.Backward(open) {
		if openName == name {
			return open[:k]
		}
	}
	return open
}

// rawTextEnd returns the offset of the end tag of the raw text element name
// whose content starts at html[start], or len(html) if it is not closed.
func rawTextEnd(html string, start int, name string) int {
	closing := "</" + name
	for i := start; i < len(html); i++ {
		if html[i] == '<' && len(html)-i >= len(closing) && strings.EqualFold(html[i:i+len(closing)], closing) {
			return i
		}
	}
	return len(html)
}
