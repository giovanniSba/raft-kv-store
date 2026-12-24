package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/giovanniSba/raft-kv-store.git/store"
)

// Server internal state
type Server struct {
	store *store.Store
}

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
		log.Fatal(err.Error())
	}

}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value := r.PathValue("value")

	s.store.Put(key, value)

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]any{"state": "success"})
	if err != nil {
		log.Fatal(err.Error())
	}
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	err := s.store.Delete(key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(map[string]any{"state": "success"})
	if err != nil {
		log.Fatal(err.Error())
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
