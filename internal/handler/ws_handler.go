package handler

import (
	"chat-real-time-golang-backend/auth"
	ws "chat-real-time-golang-backend/internal/websocket"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWS(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// 1. Lấy room
		room := r.URL.Query().Get("room")
		if room == "" {
			room = "default"
		}

		// 2. Lấy token (query hoặc header)
		token := r.URL.Query().Get("token")
		if token == "" {
			token = r.Header.Get("Authorization") // Bearer xxx
		}

		// optional: xử lý Bearer
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// 3. Verify JWT (TRƯỚC upgrade)
		claims, err := auth.VerifyToken(token)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// 4. Upgrade WS
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		log.Println("🟢 Client connected:", claims.UserID, "room:", room)

		// 5. Tạo client
		client := ws.NewClient(conn, hub, claims.UserID, room)
		client.Room = room
		client.UserID = claims.UserID // 👈 gán user

		hub.Register <- client

		// 6. Start pumps
		go client.WritePump()
		go client.ReadPump()
	}
}
