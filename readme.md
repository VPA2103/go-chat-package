# Cấu trúc dự án — chat-real-time-golang-backend

Backend chat thời gian thực (Gin + WebSocket + GORM). Điểm vào: `main.go` ở thư mục gốc.

## Sơ đồ thư mục

```
chat-real-time-golang-backend/
│
├── main.go                 # Khởi động app: .env, CORS, DB migrate, Hub, routes, static
├── go.mod
├── go.sum
├── Dockerfile
├── .env                    # (local, không commit) — có .env.example
├── .env.example
├── .gitignore
│
├── config/                 # Cấu hình runtime
│   ├── env.go              # Biến môi trường
│   └── db.go               # Kết nối DB, CORS
│
├── routes/                 # Đăng ký HTTP API theo nhóm
│   ├── route.go            # SetupRoutes: login, chat (hub), user
│   ├── login.go
│   ├── chat.go
│   └── user.go
│
├── controller/             # Handler HTTP (auth, chat, user)
│   ├── auth.go
│   ├── chat.go
│   └── user.go
│
├── middleware/              # Chuỗi middleware Gin
│   ├── auth.go
│   └── role.go
│
├── models/                  # GORM models + migrate
│   ├── user.go
│   ├── room.go
│   └── message.go
│
├── dto/                     # DTO request/response
│   └── dto.go
│
├── utils/                   # JWT, secret helpers
│   ├── jwt.go
│   └── secret.go
│
├── room/                    # Logic phòng (domain)
│   └── room.go
│
├── internal/
│   ├── handler/
│   │   └── ws_handler.go    # Nâng HTTP → WebSocket, gắn client vào Hub
│   │
│   ├── websocket/           # WebSocket: hub, client, message
│   │   ├── hub.go
│   │   ├── client.go
│   │   ├── message.go
│   │   └── BuildChatMessage.go
│   │
│   └── service/
│       ├── message.go       # Lưu/tương tác message (DB)
│       └── redis.go         # Redis publish/subscribe
│
└── static/
    └── index.html           # Trang tĩnh (nếu dùng)
```

## Luồng phụ thuộc (tóm tắt)

```mermaid
flowchart TB
  main[main.go]
  cfg[config]
  routes[routes]
  ctrl[controller]
  mw[middleware]
  ws[int: handler + websocket Hub]
  svc[int: service]
  models[models]
  main --> cfg
  main --> routes
  main --> ws
  routes --> ctrl
  routes --> ws
  ctrl --> mw
  ctrl --> models
  ctrl --> svc
  ws --> svc
  ws --> models
```

## Gói chính

| Thư mục | Vai trò |
|--------|---------|
| `config` | DB, CORS, biến môi trường |
| `routes` | Gom route REST và WebSocket |
| `controller` | Xử lý request/response HTTP |
| `middleware` | Auth, phân quyền |
| `models` | Entity GORM |
| `dto` | Cấu trúc dữ liệu trao đổi API |
| `utils` | JWT và secret |
| `room` | Logic phòng chat |
| `internal/handler` | WebSocket upgrade |
| `internal/websocket` | Hub, client, định dạng tin WS |
| `internal/service` | Message DB, Redis |
| `static` | File tĩnh |
