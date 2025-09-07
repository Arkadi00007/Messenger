// package database
//
// import (
//
//	"database/sql"
//	"log"
//
//	_ "modernc.org/sqlite"
//
// )
//
// var DB *sql.DB
//
//	func InitDB() {
//		var err error
//		DB, err = sql.Open("sqlite", "chat.db")
//		if err != nil {
//			log.Fatal(err)
//		}
//		_, err = DB.Exec("PRAGMA foreign_keys = ON;")
//		if err != nil {
//			log.Fatal("failed to enable foreign keys:", err)
//		}
//
//		// создаём таблицы
//		createUsersTable()
//		createMessagesTable()
//	}
//
// // --- создание таблицы пользователей ---
//
//	func createUsersTable() {
//		_, err := DB.Exec(`
//			CREATE TABLE IF NOT EXISTS users (
//				id INTEGER PRIMARY KEY AUTOINCREMENT,
//				username TEXT UNIQUE NOT NULL,
//				password TEXT NOT NULL
//			);
//		`)
//		if err != nil {
//			log.Fatal("createUsersTable:", err)
//		}
//	}
//
// // --- создание таблицы сообщений ---
//
//	func createMessagesTable() {
//		_, err := DB.Exec(`
//			CREATE TABLE IF NOT EXISTS messages (
//				id INTEGER PRIMARY KEY AUTOINCREMENT,
//				from_user INTEGER NOT NULL,
//				to_user   INTEGER NOT NULL,
//				message      TEXT NOT NULL,
//				created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
//				is_read      BOOLEAN DEFAULT 0,
//				FOREIGN KEY(from_user) REFERENCES users(id) ON DELETE CASCADE,
//				FOREIGN KEY(to_user)   REFERENCES users(id) ON DELETE CASCADE
//			);
//		`)
//		if err != nil {
//			log.Fatal("createMessagesTable:", err)
//		}
//	}
//
// // структура сообщения
//
//	type Message struct {
//		ID        int
//		FromUser  int
//		ToUser    int
//		Message   string
//		CreatedAt string
//		IsRead    bool
//	}
//
// // сохранить сообщение
//
//	func SaveMessage(fromUserID, toUserID int, text string) error {
//		_, err := DB.Exec(`
//	       INSERT INTO messages (from_user, to_user, message, created_at, is_read)
//	       VALUES (?, ?, ?, datetime('now'), 0)
//	   `, fromUserID, toUserID, text)
//		return err
//	}
//
// // получить переписку между 2 пользователями
//
//	func GetMessages(user1, user2 int) ([]Message, error) {
//		rows, err := DB.Query(`
//	       SELECT id, from_user, to_user, message, created_at, is_read
//	       FROM messages
//	       WHERE (from_user = ? AND to_user = ?)
//	          OR (from_user = ? AND to_user = ?)
//	       ORDER BY created_at ASC
//	   `, user1, user2, user2, user1)
//		if err != nil {
//			return nil, err
//		}
//		defer rows.Close()
//
//		var msgs []Message
//		for rows.Next() {
//			var m Message
//			var isReadInt int
//			if err := rows.Scan(&m.ID, &m.FromUser, &m.ToUser, &m.Message, &m.CreatedAt, &isReadInt); err != nil {
//				return nil, err
//			}
//			m.IsRead = isReadInt == 1
//			msgs = append(msgs, m)
//		}
//
//		return msgs, nil
//	}
package database

import (
	"database/sql"
	"errors"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "chat.db")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := DB.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		log.Fatal("failed to enable foreign keys:", err)
	}
	if _, err := DB.Exec(`PRAGMA journal_mode = WAL;`); err != nil {
		log.Fatal("failed to set journal_mode WAL:", err)
	}
	if _, err := DB.Exec(`PRAGMA synchronous = NORMAL;`); err != nil {
		log.Fatal("failed to set synchronous NORMAL:", err)
	}
	if _, err := DB.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		log.Fatal("failed to set busy_timeout:", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatal("db ping:", err)
	}

	createUsersTable()
	createMessagesTable()
	createMessagesIndexes()
}

func createUsersTable() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL
		);
	`)
	if err != nil {
		log.Fatal("createUsersTable:", err)
	}
}

func createMessagesTable() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS messages (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			from_userID     INTEGER NOT NULL,
			to_userID       INTEGER NOT NULL,
			message       TEXT    NOT NULL,
			created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
			is_read       INTEGER  DEFAULT 0 CHECK (is_read IN (0,1)),
			is_delivered  INTEGER  DEFAULT 0 CHECK (is_delivered IN (0,1)),
			FOREIGN KEY(from_userID) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY(to_userID)   REFERENCES users(id) ON DELETE CASCADE
		);
	`)
	if err != nil {
		log.Fatal("createMessagesTable:", err)
	}
}

func createMessagesIndexes() {
	if _, err := DB.Exec(`
		CREATE INDEX IF NOT EXISTS idx_messages_from_to_created
		ON messages(from_userID, to_userID, created_at);
	`); err != nil {
		log.Fatal("create index from_to:", err)
	}
	if _, err := DB.Exec(`
		CREATE INDEX IF NOT EXISTS idx_messages_to_from_created
		ON messages(to_userID, from_userID, created_at);
	`); err != nil {
		log.Fatal("create index to_from:", err)
	}
}

type Message struct {
	ID         int    `json:"id,omitempty"`
	FromUserID int    `json:"from_user_id,omitempty"`
	ToUserID   int    `json:"to_user_id,omitempty"`
	Message    string `json:"message"`
	CreatedAt  string `json:"created_at,omitempty"`
	Delivered  bool   `json:"delivered,omitempty"`
	IsRead     bool   `json:"is_read,omitempty"`
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

func GetUserIDByUsername(username string) (int, error) {
	var id int
	err := DB.QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, errors.New("user not found")
	}
	return id, err
}

func GetUsernameByID(id int) (string, error) {
	var username string
	err := DB.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&username)
	if err == sql.ErrNoRows {
		return "", errors.New("user not found")
	}
	return username, err
}

func SearchUsersByPrefix(prefix string, limit int) ([]User, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := DB.Query(`
		SELECT id, username
		FROM users
		WHERE username LIKE ? || '%'
		ORDER BY username
		LIMIT ?;
	`, prefix, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			return nil, err
		}
		res = append(res, u)
	}
	return res, nil
}

func SaveMessage(fromUserID, toUserID int, text string) error {
	_, err := DB.Exec(`
        INSERT INTO messages (from_userID, to_userID, message, is_read)
        VALUES (?, ?, ?, 0)
    `, fromUserID, toUserID, text)
	return err
}

func GetMessages(user1, user2 int) ([]Message, error) {
	rows, err := DB.Query(`
        SELECT id, from_userID, to_userID, message, created_at, is_read
        FROM messages
        WHERE (from_userID = ? AND to_userID = ?)
           OR (from_userID = ? AND to_userID = ?)
        ORDER BY created_at ASC
    `, user1, user2, user2, user1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		var isReadInt int
		if err := rows.Scan(&m.ID, &m.FromUserID, &m.ToUserID, &m.Message, &m.CreatedAt, &isReadInt); err != nil {
			return nil, err
		}
		m.IsRead = isReadInt == 1
		msgs = append(msgs, m)
	}
	return msgs, nil
}

func MarkAsRead(fromUserID, toUserID int) error {
	_, err := DB.Exec(`
		UPDATE messages
		SET is_read = 1
		WHERE from_userID = ? AND to_userID = ? AND is_read = 0
	`, fromUserID, toUserID)
	return err
}
