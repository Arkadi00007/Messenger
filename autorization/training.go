package autorization

//import (
//	"New_Project/database"
//	cryptoRand "crypto/rand"
//	"encoding/base64"
//	"encoding/json"
//	"golang.org/x/crypto/bcrypt"
//	"net/http"
//	"sync"
//	"time"
//)
//
//type session struct {
//	Username  string
//	ExpiresAt time.Time
//}
//
//var (
//	sessionsMu sync.RWMutex
//	sessions   = map[string]session{}
//)
//
//func NewSessionID() (string, error) {
//	b := make([]byte, 32)
//	if _, err := cryptoRand.Read(b); err != nil {
//		return "", err
//	}
//	return base64.RawURLEncoding.EncodeToString(b), nil
//}
//
//const sessionCookieName = "session_id"
//const sessionTTL = 24 * time.Hour
//
//func SetSessionCookie(w http.ResponseWriter, r *http.Request, username string) error {
//	id, err := NewSessionID()
//	if err != nil {
//		return err
//	}
//	sessionsMu.Lock()
//	sessions[id] = session{
//		Username:  username,
//		ExpiresAt: time.Now().Add(sessionTTL),
//	}
//	sessionsMu.Unlock()
//
//	http.SetCookie(w, &http.Cookie{
//		Name:     sessionCookieName,
//		Value:    id,
//		Path:     "/",
//		MaxAge:   int(sessionTTL.Seconds()),
//		HttpOnly: true,
//		SameSite: http.SameSiteLaxMode,
//		// Secure: true, // включи на проде (HTTPS)
//	})
//	return nil
//}
//
//func GetUserFromRequest(r *http.Request) (string, bool) {
//	c, err := r.Cookie(sessionCookieName)
//	if err != nil {
//		return "", false
//	}
//	sessionsMu.RLock()
//	s, ok := sessions[c.Value]
//	sessionsMu.RUnlock()
//	if !ok || time.Now().After(s.ExpiresAt) {
//		return "", false
//	}
//	return s.Username, true
//}
//
//func DeleteSession(w http.ResponseWriter, r *http.Request) {
//	c, err := r.Cookie(sessionCookieName)
//	if err == nil {
//		sessionsMu.Lock()
//		delete(sessions, c.Value)
//		sessionsMu.Unlock()
//	}
//	// зачистить cookie в браузере
//	http.SetCookie(w, &http.Cookie{
//		Name:     sessionCookieName,
//		Value:    "",
//		Path:     "/",
//		MaxAge:   -1,
//		HttpOnly: true,
//		SameSite: http.SameSiteLaxMode,
//	})
//}
//
//func LoginPage(w http.ResponseWriter, r *http.Request) {
//	// Если уже авторизован — сразу в профиль
//	if username, ok := GetUserFromRequest(r); ok {
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success":  true,
//			"username": username,
//		})
//		return
//	}
//
//	_ = json.NewEncoder(w).Encode(map[string]any{
//		"success": false,
//	})
//}
//
//func LoginPost(w http.ResponseWriter, r *http.Request) {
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
//	// Проверка в БД
//	var hash string
//	err := database.DB.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hash)
//	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusUnauthorized)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "invalid credentials",
//		})
//		return
//	}
//
//	// Создаём сессию (твой код SetSessionCookie)
//	if err := SetSessionCookie(w, r, username); err != nil {
//		w.Header().Set("Content-Type", "application/json")
//		w.WriteHeader(http.StatusInternalServerError)
//		_ = json.NewEncoder(w).Encode(map[string]any{
//			"success": false,
//			"error":   "cannot create session",
//		})
//		return
//	}
//
//	w.Header().Set("Content-Type", "application/json")
//	_ = json.NewEncoder(w).Encode(map[string]any{
//		"success":  true,
//		"username": username,
//	})
//}

//func LoginPost(w http.ResponseWriter, r *http.Request) {
//	if err := r.ParseForm(); err != nil {
//		http.Error(w, "bad form", http.StatusBadRequest)
//		return
//	}
//
//	username := strings.TrimSpace(r.FormValue("username"))
//	password := r.FormValue("password")
//
//	if username == "" || password == "" {
//
//		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "username/password required"})
//		return
//
//	}
//
//	// Проверяем БД
//	var hash string
//	err := database.DB.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hash)
//	if err == sql.ErrNoRows || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
//		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
//		return
//	}
//
//	// Создаём сессию
//	if err := SetSessionCookie(w, r, username); err != nil {
//		log.Println("setSessionCookie:", err)
//		http.Error(w, "internal error", http.StatusInternalServerError)
//		return
//	}
//	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "username": username})
//
//	//http.Redirect(w, r, "/profile", http.StatusSeeOther)
//}
