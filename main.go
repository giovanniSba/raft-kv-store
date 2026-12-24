package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/giovanniSba/raft-kv-store.git/api"
)

func main() {
	srv := api.NewServer()
	mux := srv.Mux()

	fmt.Println("Listening...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
