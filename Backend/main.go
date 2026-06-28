package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Message struct {
	Message string `json:"message"`
}

func hello(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	response := Message{
		Message: "Hello from Golang Backend 🚀",
	}

	json.NewEncoder(w).Encode(response)
}

func main() {

	http.HandleFunc("/api/hello", hello)

	log.Println("Server Started at :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}