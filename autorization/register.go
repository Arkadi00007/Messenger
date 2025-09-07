package autorization

import (
	"New_Project/database"
	"database/sql"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "cannot parse form", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	if username == "" || password == "" {
		http.Error(w, "username/password required", http.StatusBadRequest)
		return
	}

	var exists string
	err := database.DB.QueryRow("SELECT username FROM users WHERE username = ?", username).Scan(&exists)
	if err == nil {
		http.Error(w, "Пользователь уже существует", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "cannot hash password", http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec("INSERT INTO users (username, password) VALUES (?, ?)", username, hash)
	if err != nil {
		http.Error(w, "cannot save user", http.StatusInternalServerError)
		return
	}

	if err := SetSessionCookie(w, r, username); err != nil {
		http.Error(w, "cannot create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

//
//func RegisterHandler(w http.ResponseWriter, r *http.Request) {
//	// Разбираем форму
//	if err := r.ParseForm(); err != nil {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusBadRequest)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "cannot parse form",
//		})
//		return
//	}
//
//	username := r.FormValue("username")
//	password := r.FormValue("password")
//
//	if username == "" || password == "" {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusBadRequest)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "username/password required",
//		})
//		return
//	}
//
//	// Проверка на существующего пользователя
//	var exists string
//	err := database.DB.QueryRow("SELECT username FROM users WHERE username = ?", username).Scan(&exists)
//	if err != sql.ErrNoRows {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusConflict)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "username already exists",
//		})
//		return
//	}
//
//	// Хешируем пароль
//	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
//
//	// Вставка в БД
//	_, err = database.DB.Exec("INSERT INTO users (username, password) VALUES (?, ?)", username, hash)
//	if err != nil {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusInternalServerError)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "cannot save user",
//		})
//		return
//	}
//
//	// Возвращаем успех
//	w.Header().Set("Content-Type", "application/json")
//	_ = json.NewEncoder(w).Encode(map[string]any{
//		"success":  true,
//		"username": username,
//	})
//}
