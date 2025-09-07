package WebSocket

import (
	"New_Project/autorization"
	"New_Project/database"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// ---------------------------------------------------------------------------------
// GET /messages?with=username
//func GetMessagesHandler(w http.ResponseWriter, r *http.Request) {
//	_, username, ok := autorization.GetUserFromRequest(r)
//	if !ok {
//		http.Error(w, "Unauthorized", http.StatusUnauthorized)
//		return
//	}
//
//	with := r.URL.Query().Get("with")
//	if with == "" {
//		http.Error(w, "НЕМА параметра ", http.StatusBadRequest)
//		return
//	}
//	user2ID,_ := strconv.Atoi(with)
//	var user1ID int
//
//	err := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&user1ID)
//	if err != nil {
//		http.Error(w, "User not found", http.StatusNotFound)
//		return
//	}
//	err = database.DB.QueryRow("SELECT id FROM users WHERE username = ?", with).Scan(&user2ID)
//	if err != nil {
//		http.Error(w, " user not found", http.StatusNotFound)
//		return
//	}
//
//	messages, err := database.GetMessages(user1ID, user2ID)
//	if err != nil {
//		http.Error(w, "DB error", http.StatusInternalServerError)
//		return
//	}
//	w.Header().Set("Content-Type", "application/json; charset=utf-8")
//	_ = json.NewEncoder(w).Encode(messages)
//
//}

//---------------------------------------------------------------------------------

//// GET /dialogs
//func GetDialogsHandler(w http.ResponseWriter, r *http.Request) {
//	_, username, ok := autorization.GetUserFromRequest(r)
//	if !ok {
//		http.Error(w, "Unauthorized", http.StatusUnauthorized)
//		return
//	}
//
//	var userID int
//	err := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&userID)
//	if err != nil {
//		http.Error(w, "User not found", http.StatusNotFound)
//		return
//	}
//
//	rows, err := database.DB.Query(`
//        SELECT DISTINCT
//            CASE
//                WHEN from_user = ? THEN to_user
//                ELSE from_user
//            END AS other_user_id
//        FROM messages
//        WHERE from_user = ? OR to_user = ?`,
//		userID, userID, userID,
//	)
//	if err != nil {
//		http.Error(w, "DB error", http.StatusInternalServerError)
//		return
//	}
//	defer rows.Close()
//
//	type Dialog struct {
//		Username string `json:"username"`
//		LastMsg  string `json:"last_msg"`
//		Created  string `json:"created_at"`
//	}
//
//	dialogs := []Dialog{}
//
//	for rows.Next() {
//		var otherID int
//		if err := rows.Scan(&otherID); err != nil {
//			continue
//		}
//
//		var otherName string
//		err = database.DB.QueryRow("SELECT username FROM users WHERE id = ?", otherID).Scan(&otherName)
//		if err != nil {
//			continue
//		}
//
//		var lastMsg, created string
//		err = database.DB.QueryRow(`
//            SELECT message, created_at
//            FROM messages
//            WHERE (from_user = ? AND to_user = ?) OR (from_user = ? AND to_user = ?)
//            ORDER BY created_at DESC LIMIT 1`,
//			userID, otherID, otherID, userID,
//		).Scan(&lastMsg, &created)
//		if err != nil {
//			continue
//		}
//
//		dialogs = append(dialogs, Dialog{
//			Username: otherName,
//			LastMsg:  lastMsg,
//			Created:  created,
//		})
//	}
//
//	w.Header().Set("Content-Type", "application/json")
//	json.NewEncoder(w).Encode(dialogs)
//}

// ОПТИМИЗИРОВАННЫЙ КОД ФУНКЦИИ (МОМЕНТ С КОЛИЧЕСТВОМ ОБРАЩЕНИЙ К БАЗЕ ДАННЫХ)
//func GetDialogsHandler(w http.ResponseWriter, r *http.Request) {
//	_, username, ok := autorization.GetUserFromRequest(r)
//	if !ok {
//		http.Error(w, "Unauthorized", http.StatusUnauthorized)
//		return
//	}
//
//	var userID int
//	err := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&userID)
//	if err != nil {
//		http.Error(w, "User not found", http.StatusNotFound)
//		return
//	}
//
//	rows, err := database.DB.Query(`
//		SELECT u.username, m.message, m.created_at
//		FROM messages m
//		JOIN (
//			SELECT
//				CASE
//					WHEN from_userID = ? THEN to_userID
//					ELSE from_userID
//				END AS other_user_id,
//				MAX(created_at) AS last_created
//			FROM messages
//			WHERE from_userID = ? OR to_userID = ?
//			GROUP BY other_user_id
//		) last_msg
//		  ON (
//		      (m.from_userID = last_msg.other_user_id AND m.to_userID = ?)
//		      OR (m.to_userID = last_msg.other_user_id AND m.from_userID = ?)
//		     )
//		     AND m.created_at = last_msg.last_created
//		JOIN users u ON u.id = last_msg.other_user_id
//		ORDER BY m.created_at DESC
//	`, userID, userID, userID, userID, userID)
//	if err != nil {
//		http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
//		return
//	}
//	defer rows.Close()
//
//	type Dialog struct {
//		Username string `json:"username"`
//		LastMsg  string `json:"last_msg"`
//		Created  string `json:"created_at"`
//	}
//
//	var dialogs []Dialog
//	for rows.Next() {
//		var d Dialog
//		if err := rows.Scan(&d.Username, &d.LastMsg, &d.Created); err != nil {
//			http.Error(w, "DB scan error: "+err.Error(), http.StatusInternalServerError)
//			return
//		}
//		dialogs = append(dialogs, d)
//	}
//
//	w.Header().Set("Content-Type", "application/json; charset=utf-8")
//	if err := json.NewEncoder(w).Encode(dialogs); err != nil {
//		http.Error(w, "JSON encode error: "+err.Error(), http.StatusInternalServerError)
//	}
//}

//---------------------------------------------------------------------------------

func GetMessagesHandler(w http.ResponseWriter, r *http.Request) {
	_, _, ok := autorization.GetUserFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	with := r.URL.Query().Get("with")
	if with == "" {
		http.Error(w, "missing parametr ", http.StatusBadRequest)
		return
	}

	user2ID, err := strconv.Atoi(with)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	user1ID, _, _ := autorization.GetUserFromRequest(r)

	messages, err := database.GetMessages(user1ID, user2ID)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(messages)
}

func GetDialogsHandler(w http.ResponseWriter, r *http.Request) {
	_, username, ok := autorization.GetUserFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var userID int
	err := database.DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	rows, err := database.DB.Query(`
		SELECT u.id, u.username, m.message, m.created_at
		FROM messages m
		JOIN (
			SELECT
				CASE
					WHEN from_userID = ? THEN to_userID
					ELSE from_userID
				END AS other_user_id,
				MAX(created_at) AS last_created
			FROM messages
			WHERE from_userID = ? OR to_userID = ?
			GROUP BY other_user_id
		) last_msg
		  ON (
		      (m.from_userID = last_msg.other_user_id AND m.to_userID = ?)
		      OR (m.to_userID = last_msg.other_user_id AND m.from_userID = ?)
		     )
		     AND m.created_at = last_msg.last_created
		JOIN users u ON u.id = last_msg.other_user_id
		ORDER BY m.created_at DESC
	`, userID, userID, userID, userID, userID)
	if err != nil {
		http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
		log.Println("DB error: " + err.Error() + "stroka 260 chat.go")
		return
	}
	defer rows.Close()

	type Dialog struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
		LastMsg  string `json:"last_msg"`
		Created  string `json:"created_at"`
	}

	var dialogs []Dialog
	for rows.Next() {
		var d Dialog
		if err := rows.Scan(&d.ID, &d.Username, &d.LastMsg, &d.Created); err != nil {
			http.Error(w, "DB scan error: "+err.Error(), http.StatusInternalServerError)
			http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
			log.Println("stroka 280 chat.go")
			return
		}
		dialogs = append(dialogs, d)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(dialogs)
}

func SearchUserHandler(w http.ResponseWriter, r *http.Request) {
	_, _, ok := autorization.GetUserFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := r.URL.Query().Get("username")
	if query == "" {
		http.Error(w, "Missing username parameter", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
		SELECT id, username 
		FROM users 
		WHERE username LIKE ? 
		LIMIT 20
	`, "%"+query+"%")
	if err != nil {
		http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id int
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			http.Error(w, "DB scan error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		results = append(results, map[string]interface{}{
			"id":       id,
			"username": username,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		http.Error(w, "JSON encode error: "+err.Error(), http.StatusInternalServerError)
	}
}

func MeHandler(w http.ResponseWriter, r *http.Request) {
	userID, username, ok := autorization.GetUserFromRequest(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	resp := map[string]interface{}{
		"id":       userID,
		"username": username,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
