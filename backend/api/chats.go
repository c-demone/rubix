package api

import (
	"errors"
	"net/http"

	"github.com/c-demone/rubix/backend/chats"
)

// maxChatBytes is the largest chat the app can save.
const maxChatBytes = 8 << 20

func (s *server) chatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /assistant/chats", s.withChats(s.listChats))
	mux.HandleFunc("DELETE /assistant/chats", s.withChats(s.clearChats))
	mux.HandleFunc("POST /assistant/chats/prune", s.withChats(s.pruneChats))
	mux.HandleFunc("GET /assistant/chats/{id}", s.withChats(s.getChat))
	mux.HandleFunc("PUT /assistant/chats/{id}", s.withChats(s.saveChat))
	mux.HandleFunc("DELETE /assistant/chats/{id}", s.withChats(s.deleteChat))
}

// withChats answers 503 when this rubixd keeps no chats. The diagram is a
// query parameter, since its ID can hold any character.
func (s *server) withChats(h func(w http.ResponseWriter, r *http.Request, diagram string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Chats == nil {
			writeErr(w, http.StatusServiceUnavailable, "chat history is turned off")
			return
		}
		h(w, r, r.URL.Query().Get("diagram"))
	}
}

func chatErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, chats.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, chats.ErrBad):
		writeErr(w, http.StatusBadRequest, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, err.Error())
	}
}

func (s *server) listChats(w http.ResponseWriter, _ *http.Request, diagram string) {
	list, err := s.cfg.Chats.List(diagram)
	if err != nil {
		chatErr(w, err)
		return
	}
	writeJSON(w, 200, list)
}

func (s *server) getChat(w http.ResponseWriter, r *http.Request, diagram string) {
	c, err := s.cfg.Chats.Get(diagram, r.PathValue("id"))
	if err != nil {
		chatErr(w, err)
		return
	}
	writeJSON(w, 200, c)
}

func (s *server) saveChat(w http.ResponseWriter, r *http.Request, diagram string) {
	var c chats.Chat
	r.Body = http.MaxBytesReader(w, r.Body, maxChatBytes)
	if !decode(w, r, &c) {
		return
	}
	c.ID, c.DiagramID = r.PathValue("id"), diagram
	sum, err := s.cfg.Chats.Save(c)
	if err != nil {
		chatErr(w, err)
		return
	}
	writeJSON(w, 200, sum)
}

func (s *server) deleteChat(w http.ResponseWriter, r *http.Request, diagram string) {
	if err := s.cfg.Chats.Delete(diagram, r.PathValue("id")); err != nil {
		chatErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) clearChats(w http.ResponseWriter, _ *http.Request, _ string) {
	if err := s.cfg.Chats.Clear(); err != nil {
		chatErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pruneChats removes chats older than Settings › Assistant's number of days.
// The app asks at start, once an hour, and when the setting changes.
func (s *server) pruneChats(w http.ResponseWriter, r *http.Request, _ string) {
	var q struct {
		Days int `json:"days"`
	}
	if !decode(w, r, &q) {
		return
	}
	n, err := s.cfg.Chats.Prune(q.Days)
	if err != nil {
		chatErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]int{"removed": n})
}
