package WebSocket

import (
	"New_Project/autorization"
	"New_Project/database"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type Message struct {
	From_UserID int    `json:"from_user_id"`
	To_UserID   int    `json:"to_user_id"`
	Message     string `json:"message"`
	SendAt      string `json:"send_at"`
	Delivered   bool   `json:"delivered"`
}

type Client struct {
	Conn     *websocket.Conn
	Send     chan []byte
	UserID   int
	Username string
}

type Hub struct {
	Clients     map[*Client]bool
	ClientsByID map[int]*Client
	Register    chan *Client
	Unregister  chan *Client
	mu          sync.Mutex
}

var hub = &Hub{
	Clients:     make(map[*Client]bool),
	ClientsByID: make(map[int]*Client),
	Register:    make(chan *Client),
	Unregister:  make(chan *Client),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, //  потом добавить безопасность
}

func ServeWs(w http.ResponseWriter, r *http.Request) {
	userID, username, ok := autorization.GetUserFromRequest(r)
	if !ok {
		fmt.Println("строка 56")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Ошибка апгрейда:", err)
		return
	}

	client := &Client{
		Conn:     conn,
		Send:     make(chan []byte, 256),
		UserID:   userID,
		Username: username,
	}

	hub.Register <- client
	go sendUndeliveredMessages(client)

	go client.ReadFromConn(hub)
	go client.WriteToConn()
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			h.ClientsByID[client.UserID] = client
			h.mu.Unlock()
			fmt.Println("Пользователь зашёл:", client.Username)

		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				h.mu.Lock()
				delete(h.Clients, client)
				delete(h.ClientsByID, client.UserID)
				close(client.Send)
				h.mu.Unlock()
				fmt.Println("Пользователь вышел:", client.Username)
			}
		}
	}
}

func RunHub() {
	hub.Run()
}

func (c *Client) ReadFromConn(hub *Hub) {
	defer func() {
		hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, data, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			fmt.Println("Ошибка парсинга:", err)
			continue
		}

		msg.From_UserID = c.UserID
		msg.SendAt = time.Now().Format(time.DateTime)

		res, dbErr := database.DB.Exec(
			"INSERT INTO messages (from_userID, to_userID, message, created_at, is_delivered) VALUES (?, ?, ?, ?, 0)",
			msg.From_UserID, msg.To_UserID, msg.Message, msg.SendAt,
		)
		if dbErr != nil {
			fmt.Println("Ошибка сохранения сообщения: строка 136 вебсокет.го", dbErr)
			continue
		}

		lastInsertID, _ := res.LastInsertId()

		hub.mu.Lock()
		if receiver, ok := hub.ClientsByID[msg.To_UserID]; ok {
			encoded, _ := json.Marshal(msg)
			select {
			case receiver.Send <- encoded:
				_, err := database.DB.Exec("UPDATE messages SET is_delivered = 1 WHERE id = ?", lastInsertID)
				if err != nil {
					fmt.Println("Ошибка обновления delivered:", err)
				}
			default:
				fmt.Println("Канал переполнен :", receiver.UserID)
			}
		}
		hub.mu.Unlock()
	}
}

func (c *Client) WriteToConn() {
	defer c.Conn.Close()

	for msg := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}

func sendUndeliveredMessages(c *Client) {
	rows, err := database.DB.Query(
		"SELECT id, from_userID, message, created_at FROM messages WHERE to_userID = ? AND is_delivered = 0",
		c.UserID,
	)
	if err != nil {
		fmt.Println("Ошибка sendUndeliveredMessages:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var msgID int
		var fromID int
		var text string
		var createdAt time.Time

		if err := rows.Scan(&msgID, &fromID, &text, &createdAt); err == nil {
			msg := Message{
				From_UserID: fromID,
				To_UserID:   c.UserID,
				Message:     text,
				SendAt:      createdAt.Format(time.DateTime),
				Delivered:   true,
			}

			encoded, _ := json.Marshal(msg)
			c.Send <- encoded

			_, err := database.DB.Exec("UPDATE messages SET is_delivered = 1 WHERE id = ?", msgID)
			if err != nil {
				fmt.Println("Ошибка обновления delivered:", err)
			}
		}
	}
}
