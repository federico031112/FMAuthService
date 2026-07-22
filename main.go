package main

import (
	"encoding/json"
	"net/http"
)

type User struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var utente User
	if err := json.NewDecoder(r.Body).Decode(&utente); err != nil {
		http.Error(w, "Json non valido", http.StatusBadRequest)
	}
}

func main() {}
