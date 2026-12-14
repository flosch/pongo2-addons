package pongo2addons

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/flosch/pongo2/v8"
)

// newSet returns a template set that has the add-ons registered.
func newSet(t *testing.T) *pongo2.TemplateSet {
	t.Helper()
	set := pongo2.NewSet(t.Name(), pongo2.DefaultLoader)
	if err := Register(set); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return set
}

// renderCase is a template with its context and expected output.
type renderCase struct {
	name string
	tpl  string
	ctx  pongo2.Context
	want string
}

// runRenderCases renders every case with a fresh add-ons template set and
// compares the output.
func runRenderCases(t *testing.T, cases []renderCase) {
	t.Helper()
	set := newSet(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := set.RenderTemplateString(tc.tpl, tc.ctx)
			if err != nil {
				t.Fatalf("render %q: %v", tc.tpl, err)
			}
			if got != tc.want {
				t.Errorf("render %q:\n got: %q\nwant: %q", tc.tpl, got, tc.want)
			}
		})
	}
}

// TestInitRegistersDefaultSet checks that importing the package registers
// every filter with pongo2.DefaultSet.
func TestInitRegistersDefaultSet(t *testing.T) {
	for _, f := range filters {
		if !pongo2.DefaultSet.FilterExists(f.name) {
			t.Errorf("filter %q is not registered with DefaultSet", f.name)
		}
	}
	got, err := pongo2.RenderTemplateString(`{{ 1234|intcomma }}`, nil)
	if err != nil || got != "1,234" {
		t.Errorf("DefaultSet render = %q, %v; want %q", got, err, "1,234")
	}
}

// TestRegisterErrors checks that Register reports a nil set and name clashes.
func TestRegisterErrors(t *testing.T) {
	if err := Register(nil); err == nil {
		t.Error("Register(nil) succeeded")
	}
	set := newSet(t)
	err := Register(set)
	if err == nil || !strings.Contains(err.Error(), "'markdown'") {
		t.Errorf("second Register = %v; want a clash for markdown", err)
	}
}

// TestMarkdown checks Markdown rendering and that untrusted input cannot
// inject HTML or script links.
func TestMarkdown(t *testing.T) {
	runRenderCases(t, []renderCase{
		{"strong", `{{ "**test**"|markdown }}`, nil, "<p><strong>test</strong></p>\n"},
		{"table", "{{ text|markdown }}", pongo2.Context{"text": "| a |\n|---|\n| b |"},
			"<table>\n<thead>\n<tr>\n<th>a</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>b</td>\n</tr>\n</tbody>\n</table>\n"},
		// Regression: blackfriday passed raw HTML and javascript: links through.
		{"raw html omitted", "{{ text|markdown }}", pongo2.Context{"text": "<script>alert(1)</script>"},
			"<!-- raw HTML omitted -->\n"},
		{"inline html omitted", "{{ text|markdown }}", pongo2.Context{"text": `a <img src=x onerror=alert(1)> b`},
			"<p>a <!-- raw HTML omitted --> b</p>\n"},
		{"javascript link dropped", "{{ text|markdown }}", pongo2.Context{"text": "[x](JavaScript:alert(1))"},
			"<p><a href=\"\">x</a></p>\n"},
		{"entity-encoded javascript link dropped", "{{ text|markdown }}", pongo2.Context{"text": "[x](&#106;avascript:alert(1))"},
			"<p><a href=\"\">x</a></p>\n"},
		{"javascript autolink dropped", "{{ text|markdown }}", pongo2.Context{"text": "<javascript:alert(1)>"},
			"<p><a href=\"\">javascript:alert(1)</a></p>\n"},
		{"javascript reference link dropped", "{{ text|markdown }}", pongo2.Context{"text": "[x][r]\n\n[r]: javascript:alert(1)"},
			"<p><a href=\"\">x</a></p>\n"},
		{"javascript image dropped", "{{ text|markdown }}", pongo2.Context{"text": "![x](javascript:alert(1))"},
			"<p><img src=\"\" alt=\"x\"></p>\n"},
		{"data link dropped", "{{ text|markdown }}", pongo2.Context{"text": "[x](data:text/html;base64,PHNjcmlwdD4=)"},
			"<p><a href=\"\">x</a></p>\n"},
		{"quote in link escaped", "{{ text|markdown }}", pongo2.Context{"text": `[x]("onmouseover=alert(1))`},
			"<p><a href=\"%22onmouseover=alert(1)\">x</a></p>\n"},
		{"text escaped", "{{ text|markdown }}", pongo2.Context{"text": `5 > 3 & "q"`},
			"<p>5 &gt; 3 &amp; &quot;q&quot;</p>\n"},
	})
}

// TestNaturaltime checks relative time descriptions in both directions.
func TestNaturaltime(t *testing.T) {
	base := time.Date(2014, time.February, 1, 8, 30, 0, 0, time.UTC)
	runRenderCases(t, []renderCase{
		{"weeks from now", "{{ t|naturaltime:base }}",
			pongo2.Context{"base": base, "t": base.Add(24*7*4*time.Hour + 2*time.Hour)}, "4 weeks from now"},
		{"hours from now", "{{ t|naturaltime:base }}",
			pongo2.Context{"base": base, "t": base.Add(2 * time.Hour)}, "2 hours from now"},
		{"hours ago", "{{ base|naturaltime:t }}",
			pongo2.Context{"base": base, "t": base.Add(2 * time.Hour)}, "2 hours ago"},
		{"seconds ago", "{{ base|naturaltime:t }}",
			pongo2.Context{"base": base, "t": base.Add(4 * time.Second)}, "4 seconds ago"},
		{"pointer", "{{ t|naturaltime:base }}",
			pongo2.Context{"base": base, "t": new(base.Add(-3 * time.Minute))}, "3 minutes ago"},
		{"default now", "{{ t|naturaltime }}",
			pongo2.Context{"t": time.Now().Add(-90 * time.Minute)}, "1 hour ago"},
	})
}

// TestNaturalday checks that naturalday compares calendar days in the time
// zone of the reference time.
func TestNaturalday(t *testing.T) {
	today := time.Date(2014, time.February, 1, 8, 30, 0, 0, time.UTC)
	berlin := time.FixedZone("CET", 3600)
	runRenderCases(t, []renderCase{
		{"today", "{{ d|naturalday:ref }}", pongo2.Context{"d": today, "ref": today}, "today"},
		{"yesterday", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(-24 * time.Hour), "ref": today}, "yesterday"},
		{"tomorrow", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(24 * time.Hour), "ref": today}, "tomorrow"},
		{"three days ahead", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(72 * time.Hour), "ref": today}, "3 days from now"},
		// Regressions: the day was derived from whole hours of difference.
		{"three days ago", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(-72 * time.Hour), "ref": today}, "3 days ago"},
		{"later today", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(2 * time.Hour), "ref": today}, "today"},
		{"late yesterday", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(-10 * time.Hour), "ref": today}, "yesterday"},
		{"early tomorrow", "{{ d|naturalday:ref }}", pongo2.Context{"d": today.Add(16 * time.Hour), "ref": today}, "tomorrow"},
		{"reference zone", "{{ d|naturalday:ref }}",
			pongo2.Context{"d": time.Date(2014, time.February, 1, 23, 30, 0, 0, time.UTC), "ref": today.In(berlin)}, "tomorrow"},
	})
}

// TestTimeFilterErrors checks that time filters reject non-time arguments.
func TestTimeFilterErrors(t *testing.T) {
	set := newSet(t)
	for _, tpl := range []string{
		`{{ "x"|naturaltime }}`,
		`{{ t|naturaltime:"x" }}`,
		`{{ "x"|naturalday }}`,
		`{{ t|naturalday:1 }}`,
	} {
		if _, err := set.RenderTemplateString(tpl, pongo2.Context{"t": time.Now()}); err == nil {
			t.Errorf("render %q succeeded; want an error", tpl)
		}
	}
}

// TestIntcomma checks thousands separators for numbers and numeric strings.
func TestIntcomma(t *testing.T) {
	runRenderCases(t, []renderCase{
		{"int", "{{ 123456789|intcomma }}", nil, "123,456,789"},
		{"small", "{{ 999|intcomma }}", nil, "999"},
		{"negative", "{{ n|intcomma }}", pongo2.Context{"n": -1234567}, "-1,234,567"},
		// Regression: decimals were cut off.
		{"float keeps decimals", "{{ f|intcomma }}", pongo2.Context{"f": 1234567.25}, "1,234,567.25"},
		{"string", "{{ s|intcomma }}", pongo2.Context{"s": "1234.50"}, "1,234.50"},
		{"uint64 above MaxInt64", "{{ n|intcomma }}", pongo2.Context{"n": uint64(math.MaxUint64)}, "18,446,744,073,709,551,615"},
		{"float32", "{{ f|intcomma }}", pongo2.Context{"f": float32(1234.1)}, "1,234.1"},
		{"stringer integer unchanged", "{{ d|intcomma }}", pongo2.Context{"d": 90 * time.Minute}, "1h30m0s"},
		{"negative string below one", "{{ s|intcomma }}", pongo2.Context{"s": "-0.5"}, "-0.5"},
		// Regression: non-numeric input rendered "0".
		{"non-numeric unchanged", "{{ s|intcomma }}", pongo2.Context{"s": "abc"}, "abc"},
	})
}

// TestOrdinal checks English ordinal suffixes.
func TestOrdinal(t *testing.T) {
	runRenderCases(t, []renderCase{
		{"suffixes", "{{ 1|ordinal }} {{ 2|ordinal }} {{ 3|ordinal }} {{ 4|ordinal }} {{ 18241|ordinal }}", nil, "1st 2nd 3rd 4th 18241st"},
		{"teens", "{{ 11|ordinal }} {{ 12|ordinal }} {{ 13|ordinal }} {{ 111|ordinal }}", nil, "11th 12th 13th 111th"},
		{"string", "{{ s|ordinal }}", pongo2.Context{"s": "22"}, "22nd"},
		{"float", "{{ f|ordinal }}", pongo2.Context{"f": 3.7}, "3rd"},
		// Regression: non-numeric input rendered "0th".
		{"non-numeric unchanged", "{{ s|ordinal }}", pongo2.Context{"s": "abc"}, "abc"},
	})
}

const sentencesText = `This is a first sentence with a 4.50 number. The second one is even more fun! Isn't it? Last sentence, okay.`

// TestTruncatesentences checks sentence detection in plain text.
func TestTruncatesentences(t *testing.T) {
	runRenderCases(t, []renderCase{
		{"three", "{{ text|truncatesentences:3|safe }}", pongo2.Context{"text": sentencesText},
			"This is a first sentence with a 4.50 number. The second one is even more fun! Isn't it?"},
		{"zero", "{{ text|truncatesentences:0 }}", pongo2.Context{"text": sentencesText}, ""},
		{"negative", "{{ text|truncatesentences:-1 }}", pongo2.Context{"text": sentencesText}, ""},
	})
}

const sentencesHTML = `<div class="test"><ul><li>This is a first sentence with a 4.50 number.</li><li>The second one is even more fun! Isn't it?</li><li>Last sentence, okay.</li></ul></div>`

// TestTruncatesentencesHTML checks sentence detection in HTML and that open
// tags get closed.
func TestTruncatesentencesHTML(t *testing.T) {
	runRenderCases(t, []renderCase{
		{"two", "{{ text|truncatesentences_html:2|safe }}", pongo2.Context{"text": sentencesHTML},
			`<div class="test"><ul><li>This is a first sentence with a 4.50 number.</li><li>The second one is even more fun!</li></ul></div>`},
		{"three", "{{ text|truncatesentences_html:3|safe }}", pongo2.Context{"text": sentencesHTML},
			`<div class="test"><ul><li>This is a first sentence with a 4.50 number.</li><li>The second one is even more fun! Isn't it?</li></ul></div>`},
		{"zero", "{{ text|truncatesentences_html:0 }}", pongo2.Context{"text": sentencesHTML}, ""},
	})
}
