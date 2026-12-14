# Changelog

## v1.0.0

The first tagged release. pongo2-addons v1 works with pongo2 v8 and needs Go 1.27 or newer.

### Upgrading

- Import pongo2 as `github.com/flosch/pongo2/v8`.
- Call `Register` for every template set created with `pongo2.NewSet`. The blank import only
  registers the filters with `pongo2.DefaultSet`.
- Read the entries marked **[Backwards-Incompatible]** below.

### Features

- **`Register`**: Add the filters to any `pongo2.TemplateSet`. Importing the package now panics if
  `pongo2.DefaultSet` already has a filter of the same name, instead of silently skipping it.
- **`markdown`**: Support GitHub task lists and link bare URLs such as `www.example.com`. Like
  pongo2's `urlize`, such URLs link to `https://`, so following them sends no request in plaintext.

### Security

- **[Backwards-Incompatible]** **`markdown`**: Render with goldmark instead of blackfriday and omit raw
  HTML, `javascript:`, `vbscript:` and `file:` URLs, and `data:` URLs other than images. Before,
  untrusted input could inject `<script>` tags, event handler attributes and `javascript:` links into
  the output, which was marked safe (XSS). Markdown that relies on raw HTML now renders
  `<!-- raw HTML omitted -->` instead.
- **[Backwards-Incompatible]** **`truncatesentences_html`**: Stop marking the output safe, so
  untrusted input is escaped like any other value. For trusted HTML, add `|safe` after the filter.

### Removed

- **[Backwards-Incompatible]** `slugify`, `filesizeformat`, `timesince`, `timeuntil` and `random`:
  pongo2 has these filters built in since v7, Django-compatible. Note that pongo2's `timesince` and
  `timeuntil` render Django's durations such as `1 month` instead of `4 weeks from now`; use
  `naturaltime` for the old output.

### Bug Fixes

- **`naturalday`**: Compare calendar days in the time zone of the reference time. Before, the day was
  derived from whole hours of difference, so any time more than a day ago rendered `yesterday`, a time
  later on the same day rendered `tomorrow`, and late yesterday evening rendered `today`.
- **`naturalday`**: Fall back to `naturaltime` directly; pongo2 v8's `ApplyFilter` only knows its
  built-in filters.
- **`truncatesentences`**: Keep a last sentence that is not followed by whitespace, which was always
  dropped; keep sentences that end in a closing quote or bracket, like `He said "Go."`, which were
  dropped too; and count sentences in any script, not only those with three consecutive ASCII
  letters (Cyrillic text rendered an empty string).
- **`truncatesentences_html`**: Rewrite the HTML scanner: do not end a sentence at the dot of `4.5`
  or at a line break in the HTML source, do not append end tags for void and self-closing elements
  such as `<br>` and `<img/>` or twice for implicitly closed elements such as `<li>One<li>Two`, skip
  comments, `<script>` and `<style>` content and `>` in quoted attribute values, match tag names
  case-insensitively, and return the input unchanged if no text follows the last sentence.
- **`intcomma`**: Keep the decimals of floats and numeric strings (`1,234.5` instead of `1,234`),
  format integers above `math.MaxInt64` exactly, and return other input unchanged instead of `0`.
- **`ordinal`**: Return non-numeric input unchanged instead of `0th`.
- **`naturaltime`/`naturalday`**: Accept `*time.Time` values.

### Dependencies

- Update pongo2 to v8.0.0 and Go to 1.27.
- Replace `github.com/russross/blackfriday/v2` (unmaintained) with `github.com/yuin/goldmark`.
- Replace the 2014 fork `github.com/flosch/go-humanize` with `github.com/dustin/go-humanize` v1.1.0.
- Drop `github.com/extemporalgenome/slug` and `gopkg.in/check.v1`.

### Other

- Replace Travis CI with a GitHub Actions workflow (tests with the race detector and golangci-lint).
- Run go fmt, golangci-lint and the tests in pre-commit hooks.
- Port the tests from gocheck to the standard `testing` package. The old tests imported a different
  pongo2 module than the filters, so they never rendered with the registered filters.
