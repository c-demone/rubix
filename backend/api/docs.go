package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/docgen"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/review"
)

// The design document: POST /assistant/doc gathers the facts and has the
// model write the prose (the demo writer in demo mode); POST /docs/render
// turns that into Markdown (a .zip with the picture), Word or HTML. The app
// sends whatever diagram is open: drawn, opened from a file, or built by the
// assistant.

func (s *server) docRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /assistant/doc", s.writeDoc)
	mux.HandleFunc("POST /docs/render", s.renderDoc)
}

func (s *server) writeDoc(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Provider string     `json:"provider"`
		Model    string     `json:"model"`
		BaseURL  string     `json:"base_url"`
		Currency string     `json:"currency"`
		Diagram  ir.Diagram `json:"diagram"`
	}
	if !decode(w, r, &q) {
		return
	}
	if len(q.Diagram.Resources) == 0 {
		writeErr(w, http.StatusBadRequest, "the diagram is empty: draw or open one first")
		return
	}
	in := docgen.Input{Now: time.Now(), Review: func(d *ir.Diagram) review.Report { return review.Run(d, s.reviewSources()...) }}
	if s.cfg.Prices != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		est := pricing.Run(ctx, s.cfg.Prices, &q.Diagram, normCurrency(q.Currency))
		cancel()
		in.Estimate = &est
	}
	facts := docgen.Gather(&q.Diagram, in)

	prov, err := s.provider(q.Provider, q.Model, q.BaseURL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, demo := prov.(assistant.Demo); demo {
		writeJSON(w, 200, docgen.Doc{Facts: facts, Prose: docgen.DemoProse(facts), Writer: "demo"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	doc, err := docgen.Write(ctx, prov, facts)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, context.Canceled) {
			status = 499
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, 200, doc)
}

// maxPicture bounds the diagram picture the app sends (base64 PNG).
const maxPicture = 24 << 20

func (s *server) renderDoc(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPicture+8<<20)
	var q struct {
		Format string     `json:"format"` // md, docx, html
		Name   string     `json:"name"`   // file name without extension
		Doc    docgen.Doc `json:"doc"`
		Image  string     `json:"image"` // base64 PNG of the diagram, optional
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request: "+err.Error())
		return
	}
	var png []byte
	if q.Image != "" {
		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(q.Image, "data:image/png;base64,"))
		if err != nil || len(b) < 8 || string(b[1:4]) != "PNG" {
			writeErr(w, http.StatusBadRequest, "the picture must be a base64 PNG")
			return
		}
		png = b
	}
	// The prose is checked again: it may have come back from the app.
	q.Doc.Prose, _ = docgen.CheckNumbers(q.Doc.Prose, q.Doc.Facts)
	name := fileBase(q.Name)
	switch q.Format {
	case "md":
		b, err := q.Doc.MarkdownZip(name, png)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		send(w, b, "application/zip", name+".zip")
	case "docx":
		b, err := q.Doc.DOCX(png)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		send(w, b, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", name+".docx")
	case "html":
		send(w, []byte(q.Doc.HTML(png)), "text/html; charset=utf-8", name+".html")
	default:
		writeErr(w, http.StatusBadRequest, "format must be md, docx or html")
	}
}

func send(w http.ResponseWriter, b []byte, typ, name string) {
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(b)
}

// fileBase keeps letters, digits, spaces, dots, dashes and underscores.
func fileBase(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '.' || r == '-' || r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127 {
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "design"
	}
	return out
}
