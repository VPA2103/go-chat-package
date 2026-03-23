chat-real-time-golang-backend/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── handler/
│   │   └── ws_handler.go      👈 HandleWS của bạn
│   │
│   ├── websocket/
│   │   ├── hub.go             👈 Hub
│   │   ├── client.go          👈 Client (ReadPump, WritePump)
│   │   └── message.go         👈 WSMessage, builder
│   │
│   ├── auth/
│   │   └── jwt.go             👈 VerifyToken
│   │
│   ├── service/               👈 optional (DB, Redis)
│   │   ├── message.go         (SaveMessageToDB)
│   │   └── redis.go           (PublishRedis)
│   │
│   └── config/
│       └── config.go
│
├── go.mod
└── go.sum