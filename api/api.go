package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/giovanniSba/raft-kv-store.git/store"
)

// Server internal state
type Server struct {
	store *store.Store
}

// return a server instance
func NewServer() *Server {
	return &Server{
		store: store.NewStore(),
	}
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, ok := s.store.Get(key)
	if ok != nil {
		http.Error(w, ok.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(map[string]any{"key": key, "value": val})

	if err != nil {
		log.Printf("error: %s", err.Error())
	}

}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value := r.PathValue("value")

	s.store.Put(key, value)

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]any{"state": "success"})
	if err != nil {
		log.Printf("error: %s", err.Error())

	}
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if err := s.store.Delete(key); err != nil { // with this syntax, the code before ; got executed before the if condition. 'err' scope remain restricted to the if scope
		http.Error(w, err.Error(), http.StatusNotFound)

		switch { // handle different kind of errors
		case errors.Is(err, store.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]any{"state": "success"})
	if err != nil {
		log.Printf("error: %s", err.Error())
	}
}

// return the server multiplexer to handle routes
func (s *Server) Mux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /keys/{key}", s.handleGet)
	mux.HandleFunc("PUT /store/{key}/{value}", s.handlePut)
	mux.HandleFunc("DELETE /keys/{key}", s.handleDelete)

	return mux
}
