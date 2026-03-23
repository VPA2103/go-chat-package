package main

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/internal/handler"
	ws "chat-real-time-golang-backend/internal/websocket"
	"chat-real-time-golang-backend/models"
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
		&models.Message{},
		&models.User{},
	)
	if err != nil {
		log.Fatalf("❌ Lỗi khi migrate DB: %v", err)
	}

	routes.SetupRoutes(r)

	hub := ws.NewHub()
	go hub.Run()

	r.GET("/ws", gin.WrapF(handler.HandleWS(hub)))

	// serve static nếu cần
	//r.Static("/", "./static")

	log.Println("🚀 Server chạy tại http://localhost:8080")
	log.Fatal(r.Run(":8080"))
}
