package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

type Env struct {
	db *sql.DB
}

func (env *Env) registerHandler(w http.ResponseWriter, r *http.Request) {
	var utente User
	if err := json.NewDecoder(r.Body).Decode(&utente); err != nil {
		http.Error(w, "Json non valido", http.StatusBadRequest)
		return
	}

	var storedHash string
	var userID int
	query := "SELECT password, id FROM utenti WHERE nickname = $1"
	err := env.db.QueryRow(query, utente.Nickname).Scan(&storedHash, &userID)
	if err != nil {
		http.Error(w, "Credenziali errate", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(utente.Password))
	if err != nil {
		http.Error(w, "Credenziali Errate", http.StatusUnauthorized)
		return
	}
}

func main() {}
