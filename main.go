package main

import (
	"New_Project/Websocket"
	"New_Project/autorization"
	db "New_Project/database"
	"New_Project/views"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
)

func main() {
	db.InitDB()
	go WebSocket.RunHub()

	http.HandleFunc("/me", WebSocket.MeHandler)

	http.HandleFunc("/search", SearchHandler)
	http.HandleFunc("/dialogs", WebSocket.GetDialogsHandler)
	http.HandleFunc("/messages", WebSocket.GetMessagesHandler)

	// WebSocket
	http.HandleFunc("/ws", WebSocket.ServeWs)
	views.Templates = template.Must(template.ParseGlob("frontend/*.html"))

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			autorization.RegisterHandler(w, r)
		} else {
			if err := views.Templates.ExecuteTemplate(w, "register.html", nil); err != nil {
				http.Error(w, "cannot render template", http.StatusInternalServerError)
			}
		}
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			autorization.LoginPost(w, r)
		} else {
			if err := views.Templates.ExecuteTemplate(w, "login.html", nil); err != nil {
				http.Error(w, "cannot render template", http.StatusInternalServerError)
			}
		}
	})

	http.HandleFunc("/profile", autorization.ProfilePage)

	http.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			autorization.Logout(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	log.Println("Server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	// достаём query-параметр username из URL
	query := r.URL.Query().Get("username")

	// обращаемся к функции из database:
	users, err := db.SearchUsersByPrefix(query, 20)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}

	// возвращаем JSON с пользователями
	json.NewEncoder(w).Encode(users)
}
