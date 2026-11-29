package theme

import htmz "github.com/epistemer/htmz/embed"

// htmzFile is htmz's name in the bundle, beside ui.css and ui.js.
const htmzFile = "htmz.min.js"

// htmzScript is the pinned build of htmz that Head loads (ADR 0016).
var htmzScript = func() []byte {
	b, err := htmz.FS.ReadFile(htmz.File)
	if err != nil {
		panic("theme: htmz's embedded script: " + err.Error())
	}
	return b
}()

// htmxConfig is the JSON of ui's <meta name="htmx-config"> (amendment A11
// §2, W14):
//   - includeIndicatorStyles false: style-src 'self'; ui's CSS styles
//     .htmx-indicator;
//   - allowEval false: script-src 'self'; ui emits no hx-on and no js:;
//   - historyCacheSize 0: a restored snapshot would reopen dialogs and
//     stale selections (T11);
//   - observe: nodes other scripts insert are processed (htmz);
//   - boostDocumentAttributes: a boosted page carries <html lang dir>
//     (htmz);
//   - responseHandling: 204 isn't swapped; 2xx and 3xx are; 422 is (a
//     form with its errors, or Reply.Fail's toast); other 4xx and 5xx are
//     errors.
//
// An app's own meta after Head overrides it key by key. One that sets
// responseHandling replaces the whole list, so it must keep the 422 rule.
const htmxConfig = `{"includeIndicatorStyles":false,"allowEval":false,"historyCacheSize":0,` +
	`"observe":true,"boostDocumentAttributes":["lang","dir"],"responseHandling":[` +
	`{"code":"204","swap":false},{"code":"[23]..","swap":true},` +
	`{"code":"422","swap":true,"error":false},{"code":"[45]..","swap":false,"error":true},` +
	`{"code":"...","swap":false}]}`
