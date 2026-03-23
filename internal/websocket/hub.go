package websocket

type Hub struct {
	Rooms      map[string]map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan Message
}

type Message struct {
	Room string
	Data []byte
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]map[*Client]bool),
		Broadcast:  make(chan Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			if h.Rooms[client.Room] == nil {
				h.Rooms[client.Room] = make(map[*Client]bool)
			}
			h.Rooms[client.Room][client] = true

		case client := <-h.Unregister:
			if clients, ok := h.Rooms[client.Room]; ok {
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
