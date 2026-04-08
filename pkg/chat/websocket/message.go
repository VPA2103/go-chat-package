package websocket

type WSMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}
