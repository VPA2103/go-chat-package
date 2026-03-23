package websocket

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	UserID string
	Conn   *websocket.Conn
	Room   string
	Send   chan []byte
	Hub    *Hub
}

func NewClient(conn *websocket.Conn, hub *Hub, userID, room string) *Client {
	return &Client{
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Hub:    hub,
		UserID: userID,
		Room:   room,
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

		var msg WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {

		case "chat":
			out := BuildChatMessage(c, msg.Content)

			c.Hub.Broadcast <- Message{
				Room: c.Room,
				Data: out,
			}

			go SaveMessageToDB(c, msg.Content)

			go PublishRedis(c.Room, out)

		case "typing":
			out := BuildTypingMessage(c)

			c.Hub.Broadcast <- Message{
				Room: c.Room,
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
