package handler

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/models"
	websocket2 "chat-real-time-golang-backend/pkg/chat/websocket"
	"chat-real-time-golang-backend/room"
	"chat-real-time-golang-backend/utils"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWS(hub *websocket2.Hub) http.HandlerFunc {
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
		claims := &utils.JWTClaims{}
		log.Println("🔑 WS token raw:", token)
		log.Println("🔑 Secret:", string(utils.SecretKey()))
		parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
			return utils.SecretKey(), nil
		})
		if err != nil || !parsed.Valid {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if err != nil {
			log.Println("❌ Verify token error:", err)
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
		dbRoom := models.Room{
			ID:        roomID,
			Type:      "private",
			CreatedBy: uint(claims.UserID),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		config.DB.FirstOrCreate(&dbRoom, models.Room{ID: roomID})
		// 5. Upgrade WS
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("❌ WS upgrade failed:", err)
			http.Error(w, "upgrade failed", http.StatusInternalServerError)
			return
		}

		log.Println("🟢 Client connected:", claims.UserID, "room:", roomID)

		// 6. Tạo client
		client := websocket2.NewClient(conn, hub, uint(claims.UserID), roomID)

		hub.Register <- client

		// 7. Start pumps
		go client.WritePump()
		go client.ReadPump()
	}
}
