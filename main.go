package main

import (
	"fmt"
	"log"

	"github.com/giovanniSba/raft-kv-store.git/raft"
)

func main() {
	// srv := api.NewServer()
	// mux := srv.Mux()

	// fmt.Println("Listening...")
	// log.Fatal(http.ListenAndServe(":8080", mux))
	loadedNodes, err := raft.LoadNodesFromJSON("node_list.json")
	if err != nil {
		log.Fatal("Error: ", err.Error(), "\n")
	}
	fmt.Println(loadedNodes)
}
