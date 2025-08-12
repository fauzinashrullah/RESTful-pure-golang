package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

var db *sql.DB

// Helper untuk kirim JSON response
func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Handler utama (router manual)
func usersHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users")
	path = strings.Trim(path, "/")

	switch path {
	case "":
		switch r.Method {
		case http.MethodGet:
			rows, err := db.Query("SELECT id, username, email FROM users")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			var users []User
			for rows.Next() {
				var u User
				if err := rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				users = append(users, u)
			}
			respondJSON(w, http.StatusOK, users)
			return
		case http.MethodPost:
			var newUser User
			if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			err := db.QueryRow(
				"INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id",
				newUser.Username, newUser.Email,
			).Scan(&newUser.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			respondJSON(w, http.StatusCreated, newUser)
			return
		}
	default:
		id, err := strconv.Atoi(path)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			var u User
			err := db.QueryRow("SELECT id, username, email FROM users WHERE id=$1", id).Scan(&u.ID, &u.Username, &u.Email)
			if err == sql.ErrNoRows {
				http.NotFound(w, r)
				return
			} else if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondJSON(w, http.StatusOK, u)
			return
		case http.MethodPut:
			var updated User
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			_, err := db.Exec("UPDATE users SET username=$1, email=$2 WHERE id=$3", updated.Username, updated.Email, id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			updated.ID = id
			respondJSON(w, http.StatusOK, updated)
			return
		case http.MethodDelete:
			_, err := db.Exec("DELETE FROM users WHERE id=$1", id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func main() {
	var err error
	connStr := "postgres://postgres:password@localhost:5432/purego?sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", usersHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
