package websocket

import "chat-real-time-golang-backend/pkg/chat"

type Hub struct {
	Rooms      map[uint]map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan Message
	Service    *chat.Service
}

type Message struct {
	Room uint
	Data []byte
}

func NewHub(service *chat.Service) *Hub {
	return &Hub{
		Rooms:      make(map[uint]map[*Client]bool),
		Broadcast:  make(chan Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Service:    service, // 👈 thêm
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			if h.Rooms[client.RoomID] == nil {
				h.Rooms[client.RoomID] = make(map[*Client]bool)
			}
			h.Rooms[client.RoomID][client] = true

		case client := <-h.Unregister:
			if clients, ok := h.Rooms[client.RoomID]; ok {
				delete(clients, client)
				close(client.Send)
			}

		case msg := <-h.Broadcast:
			if clients, ok := h.Rooms[msg.Room]; ok {
				for c := range clients {
					c.Send <- msg.Data
				}
			}
		}
	}
}
