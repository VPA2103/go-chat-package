package websocket

import (
	"chat-real-time-golang-backend/pkg/chat"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	UserID uint
	Conn   *websocket.Conn
	RoomID uint
	Send   chan []byte
	Hub    *Hub
}

func NewClient(conn *websocket.Conn, hub *Hub, userID uint, roomID uint) *Client {
	return &Client{
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Hub:    hub,
		UserID: userID,
		RoomID: roomID,
	}
}

func (c *Client) ReadPump() {
	c.Conn.SetReadLimit(5120) // 5KB
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	defer func() {
		c.Hub.Unregister <- c
		go HandleDisconnect(c)
		c.Conn.Close()
	}()

	for {
		_, raw, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		log.Println("📩 RAW:", string(raw))

		var msg WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		log.Println("📩 Parsed type:", msg.Type)

		switch msg.Type {

		case "chat", "message":
			out := chat.BuildChatMessage(c.UserID, c.RoomID, msg.Content)

			c.Hub.Broadcast <- Message{
				Room: c.RoomID,
				Data: out,
			}

			go SaveMessageToDB(c, msg.Content)

			go PublishRedis(c.RoomID, out)

		case "typing":
			out := chat.BuildTypingMessage(c.UserID, c.RoomID)

			c.Hub.Broadcast <- Message{
				Room: c.RoomID,
				Data: out,
			}

		}
	}
}

const pingPeriod = 30 * time.Second

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
