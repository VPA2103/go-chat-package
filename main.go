package main

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/internal/handler"
	"chat-real-time-golang-backend/internal/infra/db"
	"chat-real-time-golang-backend/models"
	"chat-real-time-golang-backend/pkg/chat"
	ws "chat-real-time-golang-backend/pkg/chat/websocket"
	"chat-real-time-golang-backend/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("⚠Không tìm thấy file .env, dùng SECRET_KEY mặc định")
	}

	r := gin.Default()

	config.SetupCORS(r)

	config.ConnectDB()

	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Room{},
		&models.Message{},
		&models.MessageReadReceipt{}, // bảng riêng cho read receipts
		&models.RoomParticipant{},    // join table tùy chỉnh
	)
	if err != nil {
		log.Fatalf("❌ Lỗi khi migrate DB: %v", err)
	}
	repo := &db.GormRepo{DB: config.DB}
	svc := chat.NewService(repo, nil)
	hub := ws.NewHub(svc)

	routes.SetupRoutes(r, hub, svc)

	go hub.Run()

	r.GET("/ws", gin.WrapF(handler.HandleWS(hub)))

	// serve static nếu cần
	//r.Static("/", "./static")

	log.Println("🚀 Server chạy tại http://localhost:8080")
	log.Fatal(r.Run(":8080"))
}
