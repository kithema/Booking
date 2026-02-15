package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var secret = []byte("aeaeaaeeaaeeaaeaeaeaeaeaeaeaeaeaeeaeea")

func main() {
	InitDB()

	r := mux.NewRouter()
	r.HandleFunc("/api/register", register).Methods("POST")
	r.HandleFunc("/api/login", login).Methods("POST")
	r.HandleFunc("/api/bookings", authMiddleware(getBookings)).Methods("GET")
	r.HandleFunc("/api/bookings", authMiddleware(createBooking)).Methods("POST")
	r.HandleFunc("/api/bookings/{id}", authMiddleware(deleteBooking)).Methods("DELETE")
	r.HandleFunc("/api/analytics", authMiddleware(getAnalytics)).Methods("GET")

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", enableCORS(r)))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func register(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	if user.Username == "" || user.Password == "" {
		http.Error(w, "Логин и пароль обязательны", http.StatusBadRequest)
		return
	}

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Ошибка хеширования пароля", http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("INSERT INTO users (username, password) VALUES ($1, $2)", user.Username, string(hashedPass))
	if err != nil {
		http.Error(w, "Пользователь уже существует или ошибка БД", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Регистрация успешна"})
}

func login(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неверный формат", http.StatusBadRequest)
		return
	}

	var storedPass string
	var userID int
	err := db.QueryRow("SELECT id, password FROM users WHERE username=$1", user.Username).
		Scan(&userID, &storedPass)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(storedPass), []byte(user.Password)) != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       userID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, err := token.SignedString(secret)
	if err != nil {
		http.Error(w, "Ошибка создания токена", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			http.Error(w, "Токен отсутствует", http.StatusUnauthorized)
			return
		}
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Недействительный токен", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func getUserIDFromToken(r *http.Request) (int, error) {
	tokenStr := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return 0, err
	}

	idFloat, ok := claims["id"].(float64)
	if !ok {
		return 0, fmt.Errorf("user id not found in token")
	}
	return int(idFloat), nil
}

func getBookings(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.Query(
		"SELECT id, table_number, name, date, time, phone FROM bookings WHERE user_id = $1 ORDER BY date, time",
		userID,
	)
	if err != nil {
		http.Error(w, "Ошибка получения броней", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	bookings := []Booking{}
	for rows.Next() {
		var b Booking
		err := rows.Scan(&b.ID, &b.TableNumber, &b.Name, &b.Date, &b.Time, &b.Phone)
		if err != nil {
			continue
		}
		bookings = append(bookings, b)
	}

	json.NewEncoder(w).Encode(bookings)
}

func createBooking(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var b Booking
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	if b.Date == "" || b.Time == "" {
		http.Error(w, "Дата и время обязательны", http.StatusBadRequest)
		return
	}

	parsedDate, err := time.Parse("02.01.2006 15:04", b.Date+" "+b.Time)
	if err != nil {
		http.Error(w, "Неверный формат даты/времени", http.StatusBadRequest)
		return
	}

	if parsedDate.Before(time.Now()) {
		http.Error(w, "Нельзя бронировать на прошедшее время", http.StatusBadRequest)
		return
	}

	var count int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM bookings WHERE table_number = $1 AND date = $2 AND time = $3",
		b.TableNumber, b.Date, b.Time,
	).Scan(&count)
	if err != nil {
		http.Error(w, "Ошибка проверки", http.StatusInternalServerError)
		return
	}
	if count > 0 {
		http.Error(w, "Это время уже занято для данного стола", http.StatusConflict)
		return
	}

	_, err = db.Exec(
		"INSERT INTO bookings (table_number, name, date, time, phone, user_id) VALUES ($1, $2, $3, $4, $5, $6)",
		b.TableNumber, b.Name, b.Date, b.Time, b.Phone, userID,
	)
	if err != nil {
		http.Error(w, "Не удалось создать бронь", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func deleteBooking(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := mux.Vars(r)["id"]
	_, err = db.Exec(
		"DELETE FROM bookings WHERE id = $1 AND user_id = $2",
		id, userID,
	)
	if err != nil {
		http.Error(w, "Не удалось удалить", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}