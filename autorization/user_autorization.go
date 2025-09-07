package autorization

import (
	"New_Project/database"
	"New_Project/views"
	cryptoRand "crypto/rand"
	"database/sql"
	"encoding/base64"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type session struct {
	Username  string
	UserID    int
	ExpiresAt time.Time
}

var (
	sessionsMu sync.RWMutex
	sessions   = map[string]session{}
)

func NewSessionID() (string, error) {
	a := make([]byte, 32)
	if _, err := cryptoRand.Read(a); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(a), nil
}

const sessionCookieName = "session_id"
const sessionTTL = 24 * time.Hour

func SetSessionCookie(w http.ResponseWriter, r *http.Request, username string) error {
	id, err := NewSessionID()
	if err != nil {
		return err
	}

	var userID int
	errr := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&userID)
	if errr != nil {
		return errr
	}

	sessionsMu.Lock()
	sessions[id] = session{
		Username:  username,
		UserID:    userID,
		ExpiresAt: time.Now().Add(sessionTTL),
	}
	sessionsMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // в онлайн режиме надо сделать тру
	})
	return nil
}

func GetUserFromRequest(r *http.Request) (int, string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return 0, "", false
	}
	sessionsMu.RLock()
	s, ok := sessions[c.Value]
	sessionsMu.RUnlock()
	if !ok || time.Now().After(s.ExpiresAt) {
		return 0, "", false
	}
	return s.UserID, s.Username, true
}

func DeleteSession(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err == nil {
		sessionsMu.Lock()
		delete(sessions, c.Value)
		sessionsMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := GetUserFromRequest(r); ok {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	data := map[string]any{
		"Title": "Вход в систему",
	}
	if err := views.Templates.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, "cannot render template", http.StatusInternalServerError)
	}
}

func LoginPost(w http.ResponseWriter, r *http.Request) {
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

	var hash string
	err := database.DB.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hash)
	if err == sql.ErrNoRows {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		log.Println("129 stroka user_autorization: invalid credentials")
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := SetSessionCookie(w, r, username); err != nil {
		http.Error(w, "cannot create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func ProfilePage(w http.ResponseWriter, r *http.Request) {
	_, username, ok := GetUserFromRequest(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := struct {
		Username string
	}{
		Username: username,
	}

	if err := views.Templates.ExecuteTemplate(w, "profile.html", data); err != nil {
		http.Error(w, "cannot render template", http.StatusInternalServerError)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	DeleteSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
