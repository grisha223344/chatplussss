package ws

import (
	"sync"
	"time"
)

type ServerState struct {
	mu             sync.RWMutex
	connectedUsers int
	activeUsers    map[string]*Client // по username или ID
	startTime      time.Time
}

func (s *ServerState) AddUser(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connectedUsers++
	if client.Username != "" {
		s.activeUsers[client.Username] = client
	}
}

func (s *ServerState) RemoveUser(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connectedUsers--
	if client.Username != "" {
		delete(s.activeUsers, client.Username)
	}
}
