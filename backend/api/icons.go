package api

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/c-demone/rubix/backend/icons"
)

// iconPack answers what's installed and the icons themselves (kind → SVG
// text), in one call: an <img> can't send rubixd's token, so the editor
// draws them from this.
func (s *server) iconPack(w http.ResponseWriter, _ *http.Request) {
	out := struct {
		Installed *icons.Pack       `json:"installed"`
		Icons     map[string]string `json:"icons"`
		TermsURL  string            `json:"terms_url"`
	}{Icons: map[string]string{}, TermsURL: icons.TermsURL}
	if st := s.cfg.Icons; st != nil {
		p, err := st.Installed()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		out.Installed = p
		if svgs, err := st.SVGs(); err == nil && svgs != nil {
			out.Icons = svgs
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// iconLatest finds the current pack on Microsoft's page, for "Check for update".
func (s *server) iconLatest(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Icons == nil {
		writeErr(w, http.StatusNotFound, "icon packs are off")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	url, v := s.cfg.Icons.Latest(ctx)
	writeJSON(w, http.StatusOK, map[string]string{"version": v, "url": url})
}

// iconDownload downloads the current pack from Microsoft and installs it.
func (s *server) iconDownload(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Icons == nil {
		writeErr(w, http.StatusNotFound, "icon packs are off")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	p, err := s.cfg.Icons.Download(ctx)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// iconImport installs a pack zip the user downloaded themselves (the body).
func (s *server) iconImport(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Icons == nil {
		writeErr(w, http.StatusNotFound, "icon packs are off")
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, icons.MaxPack))
	if err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "that file is too big to be the Azure icon pack")
		return
	}
	p, err := s.cfg.Icons.Install(b, "", "file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// iconRemove deletes the installed pack; the built-in glyphs are used again.
func (s *server) iconRemove(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.Icons != nil {
		if err := s.cfg.Icons.Remove(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
