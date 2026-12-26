package layout

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// NavCount is how much waits behind the navigation's entry that leads to To.
type NavCount struct {
	To      ui.Link
	Waiting int64
}

// NavCounts answers the script of AppSpec.Counts with what waits now, in the request's
// language. An entry of nothing has no number, so it may be left out. Give the link that
// the entry has. The app counts only what the viewer may see: this doesn't ask the gate.
func NavCounts(w http.ResponseWriter, r *http.Request, counts ...NavCount) error {
	type count struct {
		To     string `json:"to"`
		Number string `json:"number"`
		Says   string `json:"says"`
	}
	answer := struct {
		Counts []count `json:"counts"`
	}{Counts: []count{}}
	ctx := r.Context()
	for _, c := range counts {
		if c.Waiting <= 0 {
			continue
		}
		answer.Counts = append(answer.Counts, count{To: string(links.Href(c.To)), Number: strconv.FormatInt(c.Waiting, 10), Says: appWaiting.T(ctx, c.Waiting)})
	}
	body, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(body)
	return err
}
