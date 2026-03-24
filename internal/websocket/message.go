package websocket

type WSMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type OutMessage struct {
	Type      string `json:"type"`
	UserID    uint   `json:"user_id"`
	RoomID    uint   `json:"room"`
	Content   string `json:"content,omitempty"`
	Status    string `json:"status,omitempty"`
	Timestamp int64  `json:"timestamp"`
}
