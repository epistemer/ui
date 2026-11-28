// Package spike is W0.2's spike (w-interface.md, amendment A11): htmz
// served from Go, the combobox on htmz's delay, abort and hx-expect with
// pages that load as the list scrolls, and a table whose filters sit in a
// dialog and whose pager is buttons of the state form. It goes when W2
// and W3 land.
package spike

import (
	"embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	htmz "github.com/epistemer/htmz/embed"
)

//go:embed combobox.js table.js
var scripts embed.FS

// Config is ui's htmx config as A11 §2 lists it.
const Config = `{"includeIndicatorStyles":false,"allowEval":false,"historyCacheSize":0,` +
	`"observe":true,"boostDocumentAttributes":["lang","dir"],` +
	`"responseHandling":[{"code":"204","swap":false},{"code":"[23]..","swap":true},` +
	`{"code":"422","swap":true},{"code":"[45]..","swap":false,"error":true}]}`

// Mount serves the spike under /spike/. head is the theme's Head.
func Mount(mux *http.ServeMux, head templ.Component) {
	mux.Handle("GET /spike/htmz/", http.StripPrefix("/spike/htmz/", http.FileServerFS(htmz.FS)))
	mux.Handle("GET /spike/js/", http.StripPrefix("/spike/js/", http.FileServerFS(scripts)))
	mux.HandleFunc("GET /spike/combobox", func(w http.ResponseWriter, r *http.Request) {
		page(w, r, head, "Combobox spike", comboboxPage(r))
	})
	mux.HandleFunc("GET /spike/search", search)
	mux.HandleFunc("GET /spike/signin", func(w http.ResponseWriter, r *http.Request) {
		page(w, r, head, "Sign in", `<main class="ui-page"><h1>Sign in</h1><p>Your session expired.</p></main>`)
	})
	mux.HandleFunc("GET /spike/table", func(w http.ResponseWriter, r *http.Request) {
		st := bind(r.URL.Query())
		status := http.StatusOK
		if st.err != "" {
			status = http.StatusUnprocessableEntity
		}
		w.WriteHeader(status)
		page(w, r, head, "Table spike", tablePage(st))
	})
}

func page(w http.ResponseWriter, r *http.Request, head templ.Component, title, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:")
	io.WriteString(w, `<!doctype html><html lang="en" dir="ltr"><head><meta charset="utf-8"><title>`+title+`</title>`+
		`<meta name="viewport" content="width=device-width, initial-scale=1">`+
		`<meta name="htmx-config" content='`+Config+`'>`+
		`<script src="/spike/htmz/htmx.min.js" defer></script>`)
	head.Render(r.Context(), w)
	io.WriteString(w, `<script type="module" src="/spike/js/combobox.js"></script><script type="module" src="/spike/js/table.js"></script>`+
		`</head><body hx-boost="true">`+body+`</body></html>`)
}

// The toy customers the combobox searches: 95 rows, so a search of ""
// has five pages.
var customers = func() []string {
	first := []string{"Ann", "Bob", "Cleo", "Dev", "Eli", "Fay", "Gus", "Hana", "Ivo", "Jun", "Kai", "Lea", "Mo", "Nia", "Oz", "Pia", "Quin", "Rae", "Sol"}
	last := []string{"Lee", "Moss", "Nash", "Ortiz", "Park"}
	var out []string
	for _, l := range last {
		for _, f := range first {
			out = append(out, f+" "+l)
		}
	}
	return out
}()

const limit = 20

// search is what remote.Source.Serve would answer: q, offset, a page of
// suggestions and, when there are more, the next page's link as a hidden
// item. ?slow=N delays pages after the first by N ms; ?expire=1
// redirects to a sign-in page, as an expired session does.
func search(w http.ResponseWriter, r *http.Request) {
	qv := r.URL.Query()
	if qv.Get("expire") == "1" {
		http.Redirect(w, r, "/spike/signin", http.StatusSeeOther)
		return
	}
	q := strings.ToLower(strings.TrimSpace(qv.Get("q")))
	off, _ := strconv.Atoi(qv.Get("offset"))
	if off < 0 {
		off = 0
	}
	if ms, _ := strconv.Atoi(qv.Get("slow")); ms > 0 && off > 0 {
		select {
		case <-time.After(time.Duration(ms) * time.Millisecond):
		case <-r.Context().Done():
			return
		}
	}
	var rows []int
	for i, c := range customers {
		if strings.Contains(strings.ToLower(c), q) {
			rows = append(rows, i+1)
		}
	}
	var b strings.Builder
	b.WriteString(`<ul data-ui-suggestions>`)
	end := min(off+limit, len(rows))
	for _, id := range rows[min(off, len(rows)):end] {
		fmt.Fprintf(&b, `<li role="option" aria-selected="false" data-value="%d">%s</li>`, id, html.EscapeString(customers[id-1]))
	}
	if end < len(rows) {
		next := url.Values{"q": {qv.Get("q")}, "offset": {strconv.Itoa(end)}}
		if s := qv.Get("slow"); s != "" {
			next.Set("slow", s)
		}
		fmt.Fprintf(&b, `<li hidden data-ui-next="%s"></li>`, html.EscapeString(r.URL.Path+"?"+next.Encode()))
	}
	b.WriteString(`</ul>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, b.String())
}

func comboboxPage(r *http.Request) string {
	box := func(id, label, src string) string {
		e := html.EscapeString
		return `<div class="ui-field"><label class="ui-label" for="` + id + `">` + label + `</label>` +
			`<spike-combobox class="ui-combobox" data-ui-search="` + e(src) + `"` +
			` data-ui-texts='{"results":"Results: %d","none":"No matches","failed":"Couldn&#39;t search. Try again.","loading":"Loading more","clear":"Clear"}'` +
			` hx-get="` + e(src) + `" hx-trigger="ui-search, input changed delay:250ms from:find input.ui-input"` +
			` hx-params="none" hx-target="find .ui-combobox-options" hx-select="[data-ui-suggestions] > li"` +
			` hx-swap="innerHTML" hx-sync="this:replace" hx-expect="[data-ui-suggestions]">` +
			`<input id="` + id + `" class="ui-input" type="text" name="` + id + `" value="7" inputmode="numeric" aria-describedby="` + id + `-chosen">` +
			`<span class="ui-combobox-chosen" id="` + id + `-chosen">` + customers[6] + `</span>` +
			`</spike-combobox></div>`
	}
	return `<main class="ui-page" style="max-inline-size:40rem;margin:2rem auto">` +
		`<h1>Combobox on htmz</h1>` +
		`<form method="get" action="/spike/combobox" class="ui-form">` +
		box("customer", "Customer", "/spike/search") +
		box("slow", "Customer (next pages take 1.5 s)", "/spike/search?slow=1500") +
		box("expired", "Customer (the session expired)", "/spike/search?expire=1") +
		`<p><button class="ui-button" type="submit">Save</button></p></form>` +
		`<p>Chosen: <output id="chosen">` + html.EscapeString(r.URL.RawQuery) + `</output></p></main>`
}

// The table: 57 toys with a name, a kind and whether they're in stock.
type toy struct {
	id    int
	name  string
	kind  string
	stock bool
}

var toys = func() []toy {
	kinds := []string{"puzzle", "plush", "train", "kite"}
	var out []toy
	for i := 1; i <= 57; i++ {
		out = append(out, toy{i, fmt.Sprintf("Toy %02d", i), kinds[i%4], i%3 != 0})
	}
	return out
}()

type state struct {
	q, kind, stock string
	page, size     int
	minID          string
	err            string
	rows           []toy
	total          int
}

func bind(v url.Values) state {
	st := state{q: strings.TrimSpace(v.Get("q")), kind: v.Get("kind"), stock: v.Get("stock"), page: 1, size: 10, minID: v.Get("min")}
	if n, err := strconv.Atoi(v.Get("size")); err == nil {
		st.size = max(1, min(n, 50)) // clamped, never an error
	}
	if n, err := strconv.Atoi(v.Get("page")); err == nil && n > 1 {
		st.page = n
	}
	// A changed size goes back to page 1, whichever button sent it.
	if was := v.Get("size.was"); was != "" && was != strconv.Itoa(st.size) {
		st.page = 1
	}
	from := 0
	if st.minID != "" {
		n, err := strconv.Atoi(st.minID)
		if err != nil {
			st.err = "Enter a whole number."
			return st
		}
		from = n
	}
	var all []toy
	for _, t := range toys {
		if st.q != "" && !strings.Contains(strings.ToLower(t.name), strings.ToLower(st.q)) {
			continue
		}
		if st.kind != "" && t.kind != st.kind {
			continue
		}
		if st.stock != "" && strconv.FormatBool(t.stock) != st.stock {
			continue
		}
		if t.id < from {
			continue
		}
		all = append(all, t)
	}
	st.total = len(all)
	pages := max(1, (st.total+st.size-1)/st.size)
	st.page = min(st.page, pages)
	lo := (st.page - 1) * st.size
	st.rows = all[lo:min(lo+st.size, st.total)]
	return st
}

func (st state) active() int {
	n := 0
	for _, s := range []string{st.kind, st.stock, st.minID} {
		if s != "" {
			n++
		}
	}
	return n
}

func tablePage(st state) string {
	e := html.EscapeString
	var b strings.Builder
	b.WriteString(`<main class="ui-page" style="max-inline-size:56rem;margin:2rem auto"><h1>Toys</h1>`)
	b.WriteString(`<spike-table id="toys" class="ui-table">`)
	b.WriteString(`<form id="toys-state" class="ui-table-tools" method="get" action="/spike/table" novalidate` +
		` hx-get="/spike/table" hx-target="#toys" hx-select="#toys" hx-swap="outerHTML" hx-push-url="true" hx-sync="#toys:replace">`)
	b.WriteString(`<div class="ui-table-search"><label class="ui-visually-hidden" for="toys-q">Search</label>` +
		`<input class="ui-input" type="search" id="toys-q" name="q" value="` + e(st.q) + `" autocomplete="off">` +
		`<button class="ui-button" type="submit">Search</button></div>`)
	label := "Filters"
	if n := st.active(); n > 0 {
		label = fmt.Sprintf("Filters, %d active", n)
	}
	b.WriteString(`<button class="ui-button" type="button" id="toys-filters-open" commandfor="toys-filters" command="show-modal" aria-label="` + label + `">Filters` + func() string {
		if n := st.active(); n > 0 {
			return fmt.Sprintf(` <span class="ui-badge">%d</span>`, n)
		}
		return ""
	}() + `</button>`)
	// The dialog inside the form: its controls are the form's.
	open := ""
	if st.err != "" {
		open = ` data-ui-open`
	}
	b.WriteString(`<dialog id="toys-filters" class="ui-dialog" aria-labelledby="toys-filters-title"` + open + `><h2 id="toys-filters-title">Filters of Toys</h2>`)
	sel := func(name, label, cur string, opts ...string) {
		b.WriteString(`<div class="ui-field"><label class="ui-label" for="toys-` + name + `">` + label + `</label><select class="ui-input" id="toys-` + name + `" name="` + name + `"><option value="">Any</option>`)
		for _, o := range opts {
			s := ""
			if o == cur {
				s = " selected"
			}
			b.WriteString(`<option value="` + o + `"` + s + `>` + o + `</option>`)
		}
		b.WriteString(`</select></div>`)
	}
	sel("kind", "Kind", st.kind, "puzzle", "plush", "train", "kite")
	sel("stock", "In stock", st.stock, "true", "false")
	errAttr, errText := "", ""
	if st.err != "" {
		errAttr = ` aria-invalid="true" aria-describedby="toys-min-error"`
		errText = `<p class="ui-field-error" id="toys-min-error">` + e(st.err) + `</p>`
	}
	b.WriteString(`<div class="ui-field"><label class="ui-label" for="toys-min">From id</label>` + errText +
		`<input class="ui-input" id="toys-min" name="min" value="` + e(st.minID) + `"` + errAttr + `></div>`)
	b.WriteString(`<p><button class="ui-button" type="submit" data-ui-apply>Apply</button> ` +
		`<button class="ui-button" type="button" commandfor="toys-filters" command="close">Cancel</button></p></dialog>`)
	b.WriteString(fmt.Sprintf(`<input type="hidden" name="size.was" value="%d">`, st.size))
	b.WriteString(`</form>`)
	// Chips: links that remove one filter.
	chip := func(name, text string) {
		v := url.Values{"q": {st.q}, "kind": {st.kind}, "stock": {st.stock}, "min": {st.minID}, "size": {strconv.Itoa(st.size)}}
		v.Del(name)
		b.WriteString(`<a class="ui-badge" href="/spike/table?` + e(v.Encode()) + `">` + e(text) + ` ×</a> `)
	}
	b.WriteString(`<p class="ui-table-chips">`)
	if st.kind != "" {
		chip("kind", "Kind: "+st.kind)
	}
	if st.stock != "" {
		chip("stock", "In stock: "+st.stock)
	}
	if st.minID != "" {
		chip("min", "From id: "+st.minID+func() string {
			if st.err != "" {
				return " (" + st.err + ")"
			}
			return ""
		}())
	}
	b.WriteString(`</p>`)
	b.WriteString(`<table class="ui-table-grid"><thead><tr><th>Id</th><th>Name</th><th>Kind</th><th>In stock</th></tr></thead><tbody>`)
	for _, t := range st.rows {
		b.WriteString(fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>%s</td><td>%t</td></tr>`, t.id, t.name, t.kind, t.stock))
	}
	if len(st.rows) == 0 {
		b.WriteString(`<tr><td colspan="4">No results</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
	// The pager: buttons of the state form.
	pages := max(1, (st.total+st.size-1)/st.size)
	btn := func(text, aria string, n int, current, disabled bool) {
		a := ""
		if current {
			a += ` aria-current="page"`
		}
		if disabled {
			a += ` disabled`
		}
		b.WriteString(fmt.Sprintf(`<button class="ui-button" type="submit" form="toys-state" name="page" value="%d" aria-label="%s"%s>%s</button> `, n, aria, a, text))
	}
	b.WriteString(`<nav class="ui-pagination" aria-label="Pages of Toys">`)
	lo, hi := (st.page-1)*st.size+1, min(st.page*st.size, st.total)
	if st.total == 0 {
		lo = 0
	}
	b.WriteString(fmt.Sprintf(`<p class="ui-pagination-range">%d–%d of %d</p>`, lo, hi, st.total))
	btn("First", "First", 1, false, st.page == 1)
	btn("Previous", "Previous", st.page-1, false, st.page == 1)
	for p := max(1, st.page-2); p <= min(pages, st.page+2); p++ {
		btn(strconv.Itoa(p), fmt.Sprintf("Page %d", p), p, p == st.page, false)
	}
	btn("Next", "Next", st.page+1, false, st.page == pages)
	btn("Last", "Last", pages, false, st.page == pages)
	b.WriteString(fmt.Sprintf(`<label class="ui-label" for="toys-size">Rows a page</label>`+
		`<input class="ui-input" id="toys-size" type="number" min="1" max="50" name="size" form="toys-state" value="%d" style="inline-size:6rem">`, st.size))
	b.WriteString(`</nav></spike-table></main>`)
	return b.String()
}

