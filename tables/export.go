package tables

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
)

// The CSV export (amendment A16, ADR 0019, neozp#28).

var (
	// ErrNotExportable is WriteCSV on a table that isn't Exportable, or
	// WriteFile on one that has no ExportAs either.
	ErrNotExportable = errors.Key("errors.tables.not_exportable", "this table can't be exported", errors.Invalid)
	// ErrExportRejected is WriteCSV or WriteFile on a state that isn't
	// valid: answer it as the page does, with Answer and Rejected, or an
	// action with Reply's Fail.
	ErrExportRejected = errors.Key("errors.tables.export_rejected", "the filters aren't valid", errors.Invalid)
)

// exportBatch is how many rows an export asks list for at a time.
const exportBatch = 1000

// Exportable offers the table as a CSV file: every row its search and
// filters select, in its sort, with the columns it shows. The view's
// Export link asks for it, and WriteCSV writes it.
func (t *Table[R]) Exportable() *Table[R] { t.builder("Exportable"); t.export = true; return t }

// ExportAs offers the same file through an action (amendment A22), for an
// export that is recorded, needs a permission of its own or asks a question
// first, none of which Exportable's link can do. The view's ExportItem is
// the action where that link would be, and its address carries the table's
// search, filters and sort, so the handler binds the table to its own
// request, writes the file with WriteFile, saves it and leads to it:
//
//	st := Payments.Bind(r)
//	err := st.WriteFile(file, q.ListPaymentView)
//	…
//	return components.Reply(w, r).Go(link)
//
// f binds the action, in the page's request. The action's link is a POST: a
// GET changes nothing, and Exportable is that. The saved file's address
// checks who asks for it, as this action does.
func (t *Table[R]) ExportAs(f func(context.Context) actions.Bound) *Table[R] {
	t.builder("ExportAs")
	t.exportAs = f
	return t
}

// CSV sets the text a CSV export writes for the column, in place of its
// value. An Amount column over an integer (minor units) needs it, since
// its exact decimal is the app's: an exportable table without it fails
// Check.
func (c Column[R]) CSV(f func(R) string) Column[R] {
	c.csv = nil
	if f != nil {
		c.csv = func(_ context.Context, r R) string { return f(r) }
	}
	return c
}

// CSVContext is CSV for a text in the reader's language (amendment A42): a code
// that the page's Cell shows in words is in the same words in the file.
//
//	tables.Col(c.Reason).CSVContext(func(ctx context.Context, o Order) string {
//		return reasons[o.Reason].T(ctx)
//	})
func (c Column[R]) CSVContext(f func(context.Context, R) string) Column[R] { c.csv = f; return c }

// exportParam is the parameter that asks for the file: "export.as",
// which no filter can be named, so no declaration changes meaning.
func (t *Table[R]) exportParam() string { return t.param("export.as") }

// Exporting reports whether the request asks for the CSV file: the table
// is Exportable and the query holds export.as=csv (<name>.export.as on a
// Prefixed table). The page's handler answers it with WriteCSV, after the
// same permission check as the page.
func (st *State[R]) Exporting() bool {
	return st.t.export && st.rawExport == "csv"
}

// exportItem is ExportAs's action for the rows the state selects, or nil
// when the gate, or its own If, leaves it out.
func (st *State[R]) exportItem() *actions.Item {
	t := st.t
	items := actions.Resolve(st.ctx, t.exportAs(st.ctx))
	if len(items) == 0 {
		return nil
	}
	it := items[0]
	if it.Kind != actions.Request || it.Method != http.MethodPost {
		panic("tables: " + t.name + ": ExportAs's action " + it.Label.T(st.ctx) + " doesn't post: bind it to a POST link, or offer the file with Exportable")
	}
	u, err := url.Parse(string(it.URL))
	if err != nil {
		panic("tables: " + t.name + ": ExportAs's address: " + err.Error())
	}
	q := u.Query()
	own := []string{t.param("sort")}
	if t.searches() {
		own = append(own, t.param("q"))
	}
	for _, f := range st.filters {
		own = append(own, f.params(t)...)
	}
	for _, p := range own {
		if v, ok := st.query[p]; ok {
			q[p] = v
		}
	}
	u.RawQuery = q.Encode()
	it.URL = templ.SafeURL(u.String())
	return &it
}

// WriteFile writes the file WriteCSV writes to any writer, such as one that
// saves it: every row the state's search and filters select, in its sort,
// asking list for them a thousand at a time. Run it in one read-only,
// repeatable-read transaction for a file of one moment.
//
// It returns every error, so what w holds is the whole file only when it
// returns nil. It writes nothing when the table has neither ExportAs nor
// Exportable (ErrNotExportable), the state isn't valid (ErrExportRejected)
// or the first call to list fails. It is for a request, as Bind is, and ends
// with it.
func (st *State[R]) WriteFile(w io.Writer, list func(context.Context, listing.Source) ([]R, int64, error)) error {
	if !st.t.export && st.t.exportAs == nil {
		return ErrNotExportable
	}
	if !st.valid {
		return ErrExportRejected
	}
	rows, err := st.batch(list, 0)
	if err != nil {
		return err
	}
	_, err = st.writeRows(w, list, rows)
	return err
}

// batch is the export's rows from offset.
func (st *State[R]) batch(list func(context.Context, listing.Source) ([]R, int64, error), offset int) ([]R, error) {
	q := st.ListingQuery()
	q.Limit, q.Offset, q.NoTotal = exportBatch, offset, true
	rows, _, err := list(st.ctx, q)
	return rows, err
}

// writeRows writes the head and every row, of which rows are the first
// batch, and returns how many rows were read before it ended.
func (st *State[R]) writeRows(w io.Writer, list func(context.Context, listing.Source) ([]R, int64, error), rows []R) (n int, err error) {
	out := NewCSVWriter(w)
	cols := st.t.shown()
	cells := make([]string, len(cols))
	for i, c := range cols {
		cells[i] = c.c.Label.T(st.ctx)
	}
	if err := out.Write(cells...); err != nil {
		return 0, err
	}
	for {
		for _, r := range rows {
			for i, c := range cols {
				cells[i] = exportCell(st.ctx, c, r)
			}
			if err := out.Write(cells...); err != nil {
				return n, err
			}
		}
		if err := out.Flush(); err != nil {
			return n, err
		}
		if len(rows) < exportBatch {
			return n + len(rows), nil
		}
		n += len(rows)
		if rows, err = st.batch(list, n); err != nil {
			return n, err
		}
	}
}

// WriteCSV writes the file of every row the state's search and filters
// select, in its sort, asking list for them a thousand at a time: a
// generated List<Type> method fits, and the rows are never all in memory.
// Run it in one read-only, repeatable-read transaction for a file of one
// moment.
//
// It writes nothing, and returns the error, when the table isn't
// Exportable (ErrNotExportable), the state isn't valid
// (ErrExportRejected) or the first call to list fails. A later failure,
// after the first bytes went out, aborts the response with
// http.ErrAbortHandler, so the download fails rather than ending short.
func (st *State[R]) WriteCSV(w http.ResponseWriter, list func(context.Context, listing.Source) ([]R, int64, error)) error {
	t := st.t
	if !t.export {
		return ErrNotExportable
	}
	if !st.valid {
		return ErrExportRejected
	}
	rows, err := st.batch(list, 0)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="`+t.name+`.csv"`)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if n, err := st.writeRows(w, list, rows); err != nil {
		// net/http logs nothing for http.ErrAbortHandler, so the cause is
		// logged here.
		slog.ErrorContext(st.ctx, "tables: the CSV export failed after it started", "table", t.name, "rows", n, "err", err)
		panic(http.ErrAbortHandler)
	}
	return nil
}

// shown is the columns a page shows, in order: the export's columns.
func (t *Table[R]) shown() []Column[R] {
	var out []Column[R]
	for _, c := range t.cols {
		if !c.hidden {
			out = append(out, c)
		}
	}
	return out
}

// exportCell is a cell's text in the file (ADR 0019): words in the
// reader's language, and numbers, dates and times in one fixed format.
func exportCell[R any](ctx context.Context, c Column[R], r R) string {
	if c.csv != nil {
		return c.csv(ctx, r)
	}
	v := c.c.Get(r)
	if v.Null {
		return ""
	}
	switch c.c.Kind {
	case column.Integer:
		return strconv.FormatInt(v.Int, 10)
	case column.Number:
		if v.Text != "" {
			return v.Text // a numeric's exact digits
		}
		return strconv.FormatFloat(v.Num, 'f', -1, 64)
	case column.Bool:
		if v.Bool {
			return boolYes.T(ctx)
		}
		return boolNo.T(ctx)
	case column.Date:
		if v.Time.IsZero() {
			return v.Text // "infinity", "-infinity" or ""
		}
		return v.Time.Format(time.DateOnly)
	case column.Time:
		if v.Time.IsZero() {
			return v.Text
		}
		return ui.InZone(ctx, v.Time).Format(time.RFC3339Nano)
	case column.Enum:
		if v.Enum == nil {
			return ""
		}
		return v.Enum.Label().T(ctx)
	}
	return v.Text
}

// checkExport is what Check reports of an exportable table.
func (t *Table[R]) checkExport() error {
	if t.export && t.exportAs != nil {
		return fmt.Errorf("tables: %s is Exportable and has ExportAs: the link would get round what the action records or asks", t.name)
	}
	if !t.export && t.exportAs == nil {
		return nil
	}
	for _, c := range t.shown() {
		if c.amount != nil && c.c.Kind == column.Integer && c.csv == nil {
			return fmt.Errorf("tables: %s: Amount column %q is an integer and has no CSV: an export needs its exact decimal", t.name, c.c.Name)
		}
	}
	return nil
}

// CSVWriter writes a file in the export format (ADR 0019): UTF-8 with a
// byte-order mark, CRLF line ends, RFC 4180 quoting, and a cell a
// spreadsheet would read as a formula written with a leading apostrophe,
// so that it shows as text. A cell that is a plain number, such as
// -12.50, is written as it is.
type CSVWriter struct {
	w       io.Writer
	csv     *csv.Writer
	started bool
}

// NewCSVWriter writes to w. Flush when done.
func NewCSVWriter(w io.Writer) *CSVWriter {
	c := csv.NewWriter(w)
	c.UseCRLF = true
	return &CSVWriter{w: w, csv: c}
}

// byteOrderMark tells Excel that a CSV file is UTF-8.
const byteOrderMark = "\xEF\xBB\xBF"

// Write writes one record, the byte-order mark before the first.
func (c *CSVWriter) Write(cells ...string) error {
	if !c.started {
		c.started = true
		if _, err := io.WriteString(c.w, byteOrderMark); err != nil {
			return err
		}
	}
	safe := make([]string, len(cells))
	for i, s := range cells {
		safe[i] = SafeCell(s)
	}
	return c.csv.Write(safe)
}

// Flush writes what is buffered and reports any error so far.
func (c *CSVWriter) Flush() error {
	c.csv.Flush()
	return c.csv.Error()
}

// unseen reports whether a cell that starts with r looks as if it didn't: a space
// of any kind, a control character, a byte-order mark. A tab and a line's end
// aren't among them, since SafeCell looks for those.
func unseen(r rune) bool {
	return !strings.ContainsRune("\t\r\n", r) && (unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r))
}

var plainNumber = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][+-]?[0-9]+)?$`)

// SafeCell is s as the export writes it: with an apostrophe before it
// when it starts with =, +, -, @, a tab, a carriage return or a line
// feed, after spaces too, and isn't a plain number, so a spreadsheet shows
// it rather than running it as a formula. A spreadsheet whose list separator is ';', or
// one given tab-separated text, starts a new cell after a ';' or a tab, so
// each part after one gets the same apostrophe: "a;=1" is written "a;'=1".
func SafeCell(s string) string {
	if !strings.ContainsAny(s, ";\t") {
		return safePart(s)
	}
	var b strings.Builder
	if strings.HasPrefix(strings.TrimLeftFunc(s, unseen), "\t") {
		b.WriteByte('\'') // as a cell that starts with a tab always was
	}
	for {
		i := strings.IndexAny(s, ";\t")
		if i < 0 {
			b.WriteString(safePart(s))
			return b.String()
		}
		b.WriteString(safePart(s[:i]))
		b.WriteByte(s[i])
		s = s[i+1:]
	}
}

// safePart is SafeCell for text with no ';' or tab, or the part before one.
// Some spreadsheets pass over the spaces before a formula.
func safePart(s string) string {
	said := strings.TrimLeftFunc(s, unseen)
	if said == "" || !strings.ContainsRune("=+-@\r\n", rune(said[0])) || plainNumber.MatchString(said) {
		return s
	}
	return "'" + s
}
