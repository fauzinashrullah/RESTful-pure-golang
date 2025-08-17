package main

import (
	"RESTful/internal/db"
	"RESTful/service"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

var s service.UserService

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
			users, err := s.GetAll()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				log.Println("error getAll")
				return
			}
			respondJSON(w, http.StatusOK, users)
		case http.MethodPost:
			var newUser db.CreateUserParams
			if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			user, err := s.Register(newUser)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			respondJSON(w, http.StatusCreated, user)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	default:
		id, err := strconv.Atoi(path)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			user, err := s.GetUserDetail(int32(id))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondJSON(w, http.StatusOK, user)
		case http.MethodPut:
			var updated db.UpdateUserParams
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			err := s.UpdateUser(updated, int32(id))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			respondJSON(w, http.StatusOK, updated)
		case http.MethodDelete:
			err := s.DeleteUser(int32(id))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}

	}

}

func main() {
	var err error
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	log.Println(host, port)
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, name,
	)
	log.Println(connStr)
	conn, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	queries := db.New(conn)
	s = service.NewUserService(queries)

	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", usersHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
