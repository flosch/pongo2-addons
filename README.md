# pongo2-addons

[![CI](https://github.com/flosch/pongo2-addons/actions/workflows/ci.yml/badge.svg)](https://github.com/flosch/pongo2-addons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/flosch/pongo2-addons.svg)](https://pkg.go.dev/github.com/flosch/pongo2-addons)

Official filter add-ons for [pongo2](https://github.com/flosch/pongo2) v8. Since this package uses
3rd-party libraries, it's in its own package.

## Installation

    go get github.com/flosch/pongo2-addons@v1

pongo2-addons v1 requires pongo2 v8 and Go 1.27 or newer.

## Usage

Importing the package registers all filters with pongo2's `DefaultSet`, which the package-level
functions such as `pongo2.FromString` and `pongo2.RenderTemplateString` use:

```go
import (
	"github.com/flosch/pongo2/v8"

	_ "github.com/flosch/pongo2-addons"
)
```

Template sets created with `pongo2.NewSet` only start with pongo2's built-in filters. Register the
add-ons with each of them:

```go
import (
	"log"

	"github.com/flosch/pongo2/v8"

	pongo2addons "github.com/flosch/pongo2-addons"
)

func newTemplateSet() *pongo2.TemplateSet {
	set := pongo2.NewSet("web", pongo2.MustNewLocalFileSystemLoader("templates"))
	if err := pongo2addons.Register(set); err != nil {
		log.Fatal(err)
	}
	return set
}
```

## Filters

  - Markup
     - **markdown** renders Markdown (CommonMark with GitHub tables, strikethrough, autolinks, task
       lists and definition lists) to HTML. Raw HTML in the input is omitted and `javascript:`,
       `vbscript:` and `file:` URLs as well as `data:` URLs other than images are dropped, so the output
       is safe for untrusted input. Bare URLs such as `www.example.com` link to `https://`.

  - Text
     - **truncatesentences** returns the first X sentences of a text, like `truncatewords` does
       for words: `{{ text|truncatesentences:2 }}`.
     - **truncatesentences_html** does the same for HTML and closes the tags it cuts open. The output
       is not marked safe; add `|safe` after it for trusted HTML:
       `{{ html|truncatesentences_html:2|safe }}`.

     A sentence ends at `.`, `!`, `?` or `…` followed by whitespace or a tag, so `4.50` does not end
     one. In plain text, a line break ends a sentence too.

  - Humanize
     - **[intcomma](https://docs.djangoproject.com/en/stable/ref/contrib/humanize/#intcomma)** puts
       commas between the thousands of a number: `{{ 1234567.25|intcomma }}` renders `1,234,567.25`.
     - **[ordinal](https://docs.djangoproject.com/en/stable/ref/contrib/humanize/#ordinal)** converts an
       integer to its ordinal: `{{ 2|ordinal }}` renders `2nd`.
     - **[naturaltime](https://docs.djangoproject.com/en/stable/ref/contrib/humanize/#naturaltime)**
       describes a `time.Time` relative to now or to the time given as parameter, e.g.
       `3 hours ago` or `2 weeks from now`.
     - **[naturalday](https://docs.djangoproject.com/en/stable/ref/contrib/humanize/#naturalday)** renders
       `today`, `yesterday` or `tomorrow` for a `time.Time` on that calendar day (in the time zone of the
       reference time), and falls back to `naturaltime` otherwise.

`intcomma` and `ordinal` return input that is no number unchanged, like Django.

The filters `slugify`, `filesizeformat`, `timesince`, `timeuntil` and `random` of earlier versions of
pongo2-addons are built into pongo2 since v7.

## Used libraries

I want to thank the authors of these libraries (which are being used in `pongo2-addons`):

 * [github.com/yuin/goldmark](https://github.com/yuin/goldmark)
 * [github.com/dustin/go-humanize](https://github.com/dustin/go-humanize)
