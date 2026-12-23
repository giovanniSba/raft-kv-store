package main

import (
	"fmt"

	"github.com/giovanniSba/raft-kv-store.git/store"
)

func main() {
	store := store.NewStore()
	store.Put("nome", "Giovanni")

	result := store.Delete("nome")
	if result {
		fmt.Println("Valore eliminato con successo")
	}

	s, error := store.Get("nome")
	if error != nil {
		fmt.Println(error.Error())
	}

	fmt.Println("Ottenuto: ", s)
}
