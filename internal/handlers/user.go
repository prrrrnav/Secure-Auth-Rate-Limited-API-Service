package handlers

import (
	"encoding/json"
	"go/token"
	"golang.org/x/crypto/bcrypt"
	"Gold-start/internal/models"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)


type UserHandler struct {
    // dependencies go here later
	DB *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler {
	
	return &UserHandler{DB: db}
}


func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(w, "Invalid JSON")
		return
	}

	var hashedPassword string
	err = h.DB.QueryRow("SELECT password FROM users WHERE email=$1",
	user.Email,
	).Scan(&hashedPassword)

	if err ==sql.ErrNoRows {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintln(w, "Invalid Creds")
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(user.Password),
	)

	if err != nil{
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintln(w, "Invalid credentials")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
	"email":user.Email,
	"exp": time.Now().Add(time.Hour * 24).Unix(),
})

	secret := []byte("supersecretkey")

	tokenString, err := token.SignedString(secret)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)


	fmt.Fprintf(w, tokenString)
}
