package pongo2addons

import (
	"bytes"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/flosch/pongo2/v8"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// markdownRenderer converts Markdown to HTML. Its default configuration
// omits raw HTML and drops dangerous link targets such as javascript: URLs,
// so its output is safe even for untrusted input.
var markdownRenderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.DefinitionList),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(httpsAutolinks{}, 100))),
)

// httpsAutolinks links URLs without a scheme, such as www.example.com, to
// https:// instead of goldmark's http://, like pongo2's urlize filter.
type httpsAutolinks struct{}

// Transform switches every autolink that goldmark gave a scheme to https.
func (httpsAutolinks) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if link, ok := n.(*ast.AutoLink); ok && entering && link.Protocol != nil {
			link.Protocol = []byte("https")
		}
		return ast.WalkContinue, nil
	})
}

// filterMarkdown renders the input as Markdown and returns safe HTML.
func filterMarkdown(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	var buf bytes.Buffer
	if err := markdownRenderer.Convert([]byte(in.String()), &buf); err != nil {
		return nil, &pongo2.Error{Sender: "filter:markdown", OrigError: err}
	}
	return pongo2.AsSafeValue(buf.String()), nil
}

// timeArgs returns the time of the filter input and the reference time from
// the filter parameter, which defaults to the current time.
func timeArgs(sender string, in *pongo2.Value, param *pongo2.Value) (time.Time, time.Time, error) {
	if !in.IsTime() {
		return time.Time{}, time.Time{}, &pongo2.Error{
			Sender:    sender,
			OrigError: errors.New("input is not a time.Time"),
		}
	}
	ref := time.Now()
	if param != nil && !param.IsNil() {
		if !param.IsTime() {
			return time.Time{}, time.Time{}, &pongo2.Error{
				Sender:    sender,
				OrigError: errors.New("parameter is not a time.Time"),
			}
		}
		ref = param.Time()
	}
	return in.Time(), ref, nil
}

// naturalTime describes how far t lies before or after ref, e.g. "3 days ago".
func naturalTime(t, ref time.Time) string {
	return humanize.RelTime(t, ref, "ago", "from now")
}

// filterNaturaltime describes the distance between the input time and the
// parameter time (or now), e.g. "2 hours ago" or "4 weeks from now".
func filterNaturaltime(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	t, ref, err := timeArgs("filter:naturaltime", in, param)
	if err != nil {
		return nil, err
	}
	return pongo2.AsValue(naturalTime(t, ref)), nil
}

// filterNaturalday returns "today", "yesterday" or "tomorrow" if the input
// lies on that calendar day relative to the parameter time (or now), and
// falls back to naturaltime otherwise.
func filterNaturalday(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	t, ref, err := timeArgs("filter:naturalday", in, param)
	if err != nil {
		return nil, err
	}

	y, m, d := t.In(ref.Location()).Date()
	ry, rm, rd := ref.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	refDay := time.Date(ry, rm, rd, 0, 0, 0, 0, time.UTC)

	switch days := int(day.Sub(refDay) / (24 * time.Hour)); days {
	case 0:
		return pongo2.AsValue("today"), nil
	case -1:
		return pongo2.AsValue("yesterday"), nil
	case 1:
		return pongo2.AsValue("tomorrow"), nil
	}
	return pongo2.AsValue(naturalTime(t, ref)), nil
}

// decimalRe matches plain decimal numbers like "-1234.50".
var decimalRe = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// groupThousands puts commas between the thousands of the integer part of a
// plain decimal number.
func groupThousands(s string) string {
	var b strings.Builder
	if rest, ok := strings.CutPrefix(s, "-"); ok {
		b.WriteByte('-')
		s = rest
	}
	intPart, frac, hasFrac := strings.Cut(s, ".")
	for i := range len(intPart) {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(intPart[i])
	}
	if hasFrac {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	return b.String()
}

// filterIntcomma puts commas between the thousands of a number or numeric
// string, keeping its decimals, and returns other input unchanged.
func filterIntcomma(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	switch {
	case in.IsFloat():
		f := in.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return in, nil
		}
		bitSize := 64
		if _, ok := in.Interface().(float32); ok {
			bitSize = 32
		}
		return pongo2.AsValue(groupThousands(strconv.FormatFloat(f, 'f', -1, bitSize))), nil
	case in.IsInteger(), in.IsString():
		// String gives the exact digits of any integer type, even above MaxInt64.
		s := strings.TrimSpace(in.String())
		if decimalRe.MatchString(s) {
			return pongo2.AsValue(groupThousands(s)), nil
		}
	}
	return in, nil
}

// asInt converts a number or integer string to an int like Python's int().
func asInt(in *pongo2.Value) (int, bool) {
	switch {
	case in.IsInteger():
		return in.Integer(), true
	case in.IsFloat():
		f := in.Float()
		if math.IsNaN(f) || math.Abs(f) >= math.MaxInt64 {
			return 0, false
		}
		return int(f), true
	case in.IsString():
		n, err := strconv.Atoi(strings.TrimSpace(in.String()))
		return n, err == nil
	}
	return 0, false
}

// filterOrdinal turns a number into its English ordinal, e.g. "2nd", and
// returns other input unchanged.
func filterOrdinal(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, error) {
	n, ok := asInt(in)
	if !ok {
		return in, nil
	}
	return pongo2.AsValue(humanize.Ordinal(n)), nil
}
