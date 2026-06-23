package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq" // <--- import the driver

	"golang.org/x/crypto/bcrypt"
)

var (
	LoginTmpl    = template.Must(template.ParseFiles("templates/login.html"))
	RegisterTmpl = template.Must(template.ParseFiles("templates/register.html"))
	db           *sql.DB
)

// InitDB should be called once in main.go
func InitDB(dataSource string) {
	var err error
	db, err = sql.Open("postgres", dataSource)
	if err != nil {
		panic(err)
	}

	// Retry connecting to DB with backoff (PostgreSQL may not be ready yet)
	for i := 0; i < 30; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		log.Printf("Waiting for database... (%d/30): %v", i+1, err)
		time.Sleep(time.Second)
	}
	if err != nil {
		panic(fmt.Errorf("database not reachable after 30 attempts: %w", err))
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL
		)
	`)
	if err != nil {
		panic(err)
	}
}

// ---------------- Register ----------------

func ShowRegister(w http.ResponseWriter, r *http.Request) {
	RegisterTmpl.Execute(w, nil)
}

func Register(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := r.Form.Get("email")
	password := r.Form.Get("password")
	confirm := r.Form.Get("confirm_password")

	if password != confirm {
		http.Error(w, "Passwords do not match", http.StatusBadRequest)
		return
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	_, err := db.Exec("INSERT INTO users (email, password) VALUES ($1, $2)", email, string(hashed))
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ---------------- Login ----------------

func ShowLogin(w http.ResponseWriter, r *http.Request) {
	LoginTmpl.Execute(w, nil)
}

func Login(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := r.Form.Get("email")
	password := r.Form.Get("password")

	var id int
	var hashed string
	err := db.QueryRow("SELECT id, password FROM users WHERE email=$1", email).Scan(&id, &hashed)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)) != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// Simple session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    fmt.Sprintf("%d_%d", id, time.Now().Unix()),
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Path:     "/",
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
