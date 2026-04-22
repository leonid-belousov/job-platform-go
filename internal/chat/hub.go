package chat

import "encoding/json"

type userEvent struct {
	UserID int64
	Event  OutgoingEvent
}

type Hub struct {
	clientsByUser map[int64]map[*Client]struct{}
	register      chan *Client
	unregister    chan *Client
	sendToUser    chan userEvent
}

func NewHub() *Hub {
	return &Hub{
		clientsByUser: make(map[int64]map[*Client]struct{}),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		sendToUser:    make(chan userEvent, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			if _, ok := h.clientsByUser[client.UserID]; !ok {
				h.clientsByUser[client.UserID] = make(map[*Client]struct{})
			}
			h.clientsByUser[client.UserID][client] = struct{}{}

		case client := <-h.unregister:
			if clients, ok := h.clientsByUser[client.UserID]; ok {
				if _, exists := clients[client]; exists {
					delete(clients, client)
					close(client.Send)
				}
				if len(clients) == 0 {
					delete(h.clientsByUser, client.UserID)
				}
			}

		case message := <-h.sendToUser:
			clients, ok := h.clientsByUser[message.UserID]
			if !ok {
				continue
			}

			payload, err := json.Marshal(message.Event)
			if err != nil {
				continue
			}

			for client := range clients {
				select {
				case client.Send <- payload:
				default:
					close(client.Send)
					delete(clients, client)
				}
			}

			if len(clients) == 0 {
				delete(h.clientsByUser, message.UserID)
			}
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) SendToUser(userID int64, event OutgoingEvent) {
	h.sendToUser <- userEvent{
		UserID: userID,
		Event:  event,
	}
}
