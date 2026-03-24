package handler

import (
	"chat-real-time-golang-backend/auth"
	ws "chat-real-time-golang-backend/internal/websocket"
	"chat-real-time-golang-backend/room"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWS(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// 1. Lấy token
		token := r.URL.Query().Get("token")
		if token == "" {
			token = r.Header.Get("Authorization")
		}

		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// 2. Verify JWT
		claims, err := auth.VerifyToken(token)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// 3. Lấy targetUserID từ query
		targetIDStr := r.URL.Query().Get("target_user_id")
		if targetIDStr == "" {
			http.Error(w, "missing target_user_id", http.StatusBadRequest)
			return
		}

		targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid target_user_id", http.StatusBadRequest)
			return
		}

		// 4. Generate room
		roomID := room.GeneratePrivateRoomID(uint(claims.UserID), uint(targetUserID))

		// 5. Upgrade WS
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		log.Println("🟢 Client connected:", claims.UserID, "room:", roomID)

		// 6. Tạo client
		client := ws.NewClient(conn, hub, uint(claims.UserID), roomID)

		hub.Register <- client

		// 7. Start pumps
		go client.WritePump()
		go client.ReadPump()
	}
}
