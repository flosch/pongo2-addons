package pongo2addons

import (
	"errors"
	"fmt"

	"github.com/flosch/pongo2/v8"
)

// filters lists the filters of this package in registration order.
var filters = []struct {
	name string
	fn   pongo2.FilterFunction
}{
	{"markdown", filterMarkdown},
	{"truncatesentences", filterTruncatesentences},
	{"truncatesentences_html", filterTruncatesentencesHTML},
	{"naturaltime", filterNaturaltime},
	{"naturalday", filterNaturalday},
	{"intcomma", filterIntcomma},
	{"ordinal", filterOrdinal},
}

// Register adds the filters of this package to set and reports every filter
// that could not be registered, for example because the set already has a
// filter with the same name.
func Register(set *pongo2.TemplateSet) error {
	if set == nil {
		return errors.New("pongo2addons: template set must not be nil")
	}
	var errs []error
	for _, f := range filters {
		if err := set.RegisterFilter(f.name, f.fn); err != nil {
			errs = append(errs, fmt.Errorf("pongo2addons: %w", err))
		}
	}
	return errors.Join(errs...)
}

// init registers the filters with pongo2.DefaultSet and panics on a name
// clash, so that a pongo2 release that adds a filter of the same name is
// noticed instead of silently changing which filter templates use.
func init() {
	if err := Register(pongo2.DefaultSet); err != nil {
		panic(err)
	}
}
