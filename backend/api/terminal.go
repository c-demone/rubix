package api

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/terminal"
)

type terminalRequest struct {
	Diagram    *ir.Diagram `json:"diagram"`
	Connection string      `json:"connection"`
	Resource   string      `json:"resource"` // the VM's box id
	Cols       int         `json:"cols"`
	Rows       int         `json:"rows"`
}

// openTerminal opens a shell on a deployed VM through Azure Bastion (demo
// connections get a simulated one).
func (s *server) openTerminal(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Terminal == nil {
		writeErr(w, http.StatusNotImplemented, "the terminal is turned off")
		return
	}
	var in terminalRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Diagram == nil {
		writeErr(w, 400, "diagram is required")
		return
	}
	if in.Cols == 0 || in.Rows == 0 {
		in.Cols, in.Rows = 100, 30
	}
	t, err := terminal.Resolve(in.Diagram, in.Resource)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	c, err := s.cfg.Auth.Get(in.Connection)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	var sess terminal.Session
	fingerprint := ""
	switch c.Method {
	case "demo":
		sess = terminal.NewDemo(t)
	case "interactive":
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		signin, err := s.cfg.Auth.Open(ctx, c.ID, *in.Diagram.Metadata.Target)
		if err != nil {
			writeErr(w, 403, err.Error())
			return
		}
		home := s.cfg.Home
		if home == "" {
			home, _ = os.UserHomeDir()
		}
		b := &terminal.Bastion{Home: home, HostsFile: s.cfg.TerminalHosts, Env: signin.Env}
		sess, fingerprint, err = b.Open(ctx, t, in.Cols, in.Rows)
		signin.Close()
		if err != nil {
			writeErr(w, 502, err.Error())
			return
		}
	default:
		writeErr(w, 400, "the terminal needs a browser sign-in connection: it opens the Bastion tunnel with that sign-in's Azure CLI")
		return
	}
	id := s.cfg.Terminal.Add(sess)
	writeJSON(w, 201, map[string]string{"id": id, "vm": t.VMName, "bastion": t.BastionName, "user": t.AdminUsername, "host_key": fingerprint})
}

// terminalStream sends a session's output as server-sent events (base64).
func (s *server) terminalStream(w http.ResponseWriter, r *http.Request) {
	out, done, err := s.cfg.Terminal.Output(r.PathValue("id"))
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, ": open\n\n")
	fl.Flush()
	for {
		select {
		case b := <-out:
			fmt.Fprintf(w, "event: data\ndata: %s\n\n", base64.StdEncoding.EncodeToString(b))
			fl.Flush()
		case <-done:
		drain:
			for {
				select {
				case b := <-out:
					fmt.Fprintf(w, "event: data\ndata: %s\n\n", base64.StdEncoding.EncodeToString(b))
				default:
					break drain
				}
			}
			fmt.Fprint(w, "event: end\ndata: {}\n\n")
			fl.Flush()
			return
		case <-r.Context().Done():
			return
		}
	}
}

func (s *server) terminalInput(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Data string `json:"data"`
	}
	if !decode(w, r, &in) {
		return
	}
	b, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		writeErr(w, 400, "data must be base64")
		return
	}
	if err := s.cfg.Terminal.Input(r.PathValue("id"), b); err != nil {
		writeErr(w, statusFor(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) terminalResize(w http.ResponseWriter, r *http.Request) {
	var in struct{ Cols, Rows int }
	if !decode(w, r, &in) {
		return
	}
	if err := s.cfg.Terminal.Resize(r.PathValue("id"), in.Cols, in.Rows); err != nil {
		writeErr(w, statusFor(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) closeTerminal(w http.ResponseWriter, r *http.Request) {
	s.cfg.Terminal.Close(r.PathValue("id"))
	w.WriteHeader(http.StatusNoContent)
}

func statusFor(err error) int {
	if errors.Is(err, terminal.ErrNoSession) {
		return 404
	}
	return 400
}
