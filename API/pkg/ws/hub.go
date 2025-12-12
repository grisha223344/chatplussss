package ws

import (
	"log"
	"sync"

	"github.com/google/uuid"
)

type Hub struct {
	mu        sync.RWMutex
	clients   map[uuid.UUID]*Client // userID -> Client
	broadcast chan []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:   make(map[uuid.UUID]*Client),
		broadcast: make(chan []byte, 256),
	}
}

func (h *Hub) register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client
	//serverState.AddUser(client)

	//log.Printf("Клиент подключен. Всего: %d", serverState.connectedUsers)
}

func (h *Hub) unregister(userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, userID)
	//serverState.RemoveUser(h.clients[userID])

	log.Println("Клиент отключен")
}
