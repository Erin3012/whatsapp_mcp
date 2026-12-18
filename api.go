package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// API local (solo 127.0.0.1) que usa el servidor MCP para hablar con el daemon,
// ya que la sesión de WhatsApp solo puede estar abierta en un proceso.
func apiHandler(w *WA) http.Handler {
	mux := http.NewServeMux()
	out := func(rw http.ResponseWriter, v any, err error) {
		rw.Header().Set("Content-Type", "application/json")
		if err != nil {
			rw.WriteHeader(500)
			v = map[string]string{"error": err.Error()}
		}
		_ = json.NewEncoder(rw).Encode(v)
	}
	n := func(r *http.Request, def int) int {
		if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 200 {
			return v
		}
		return def
	}
	mux.HandleFunc("/chats", func(rw http.ResponseWriter, r *http.Request) {
		v, err := w.Store.Chats(n(r, 30))
		out(rw, v, err)
	})
	mux.HandleFunc("/messages", func(rw http.ResponseWriter, r *http.Request) {
		chat := r.URL.Query().Get("chat")
		if jid, err := ParseJID(chat); err == nil {
			chat = jid.String()
		}
		v, err := w.Store.Recent(chat, n(r, 30))
		out(rw, v, err)
	})
	mux.HandleFunc("/search", func(rw http.ResponseWriter, r *http.Request) {
		v, err := w.Store.Search(r.URL.Query().Get("q"), n(r, 30))
		out(rw, v, err)
	})
	mux.HandleFunc("/send", func(rw http.ResponseWriter, r *http.Request) {
		var body struct{ To, Text string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.To == "" || body.Text == "" {
			out(rw, nil, errBadRequest)
			return
		}
		out(rw, map[string]string{"status": "enviado"}, w.SendText(r.Context(), body.To, body.Text))
	})
	return mux
}
