package tables

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/epistemer/errors"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
)

// The CSV export (amendment A16, ADR 0019, neozp#28).

var (
	// ErrNotExportable is WriteCSV on a table that isn't Exportable.
	ErrNotExportable = errors.Key("errors.tables.not_exportable", "this table can't be exported", errors.Invalid)
	// ErrExportRejected is WriteCSV on a state that isn't valid: answer
	// it as the page does, with Answer and Rejected.
	ErrExportRejected = errors.Key("errors.tables.export_rejected", "the filters aren't valid", errors.Invalid)
)

// exportBatch is how many rows WriteCSV asks list for at a time.
const exportBatch = 1000

// Exportable offers the table as a CSV file: every row its search and
// filters select, in its sort, with the columns it shows. The view's
// Export link asks for it, and WriteCSV writes it.
func (t *Table[R]) Exportable() *Table[R] { t.builder("Exportable"); t.export = true; return t }

// CSV sets the text a CSV export writes for the column, in place of its
// value. An Amount column over an integer (minor units) needs it, since
// its exact decimal is the app's: an exportable table without it fails
// Check.
func (c Column[R]) CSV(f func(R) string) Column[R] { c.csv = f; return c }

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
	base := st.ListingQuery()
	batch := func(offset int) ([]R, error) {
		q := base
		q.Limit, q.Offset, q.NoTotal = exportBatch, offset, true
		rows, _, err := list(st.ctx, q)
		return rows, err
	}
	rows, err := batch(0)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="`+t.name+`.csv"`)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	out := NewCSVWriter(w)
	cols := t.shown()
	head := make([]string, len(cols))
	for i, c := range cols {
		head[i] = c.c.Label.T(st.ctx)
	}
	offset := 0
	// abort ends a download that has started. net/http logs nothing for
	// http.ErrAbortHandler, so the cause is logged here.
	abort := func(err error) {
		if err != nil {
			slog.ErrorContext(st.ctx, "tables: the CSV export failed after it started", "table", t.name, "rows", offset, "err", err)
			panic(http.ErrAbortHandler)
		}
	}
	abort(out.Write(head...))
	cells := make([]string, len(cols))
	for {
		for _, r := range rows {
			for i, c := range cols {
				cells[i] = exportCell(st.ctx, c, r)
			}
			abort(out.Write(cells...))
		}
		abort(out.Flush())
		if len(rows) < exportBatch {
			return nil
		}
		offset += len(rows)
		rows, err = batch(offset)
		abort(err)
	}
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
		return c.csv(r)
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
	if !t.export {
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

var plainNumber = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][+-]?[0-9]+)?$`)

// SafeCell is s as the export writes it: with an apostrophe before it
// when it starts with =, +, -, @, a tab, a carriage return or a line
// feed and isn't a plain number, so a spreadsheet shows it rather than
// running it as a formula. A spreadsheet whose list separator is ';', or
// one given tab-separated text, starts a new cell after a ';' or a tab, so
// each part after one gets the same apostrophe: "a;=1" is written "a;'=1".
func SafeCell(s string) string {
	if !strings.ContainsAny(s, ";\t") {
		return safePart(s)
	}
	var b strings.Builder
	if s[0] == '\t' {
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
func safePart(s string) string {
	if s == "" || !strings.ContainsRune("=+-@\r\n", rune(s[0])) || plainNumber.MatchString(s) {
		return s
	}
	return "'" + s
}
