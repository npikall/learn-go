package main

import (
	"log"
	"net/http"
)

func main() {
	srv := NewPlayerServer(NewInMemoryPlayerStore())
	log.Fatal(http.ListenAndServe(":8080", srv))
}
