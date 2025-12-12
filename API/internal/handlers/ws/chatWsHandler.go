package ws

import (
	"chatplus/config"
	"chatplus/internal/repositories"
	"chatplus/internal/services"
	"chatplus/pkg/db"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type ChatWsHandler struct {
	Config         *config.Config
	Db             *db.Db
	UserRepository *repositories.UserRepository
	AuthService    *services.AuthService
}

func NewChatWsHandler(db *db.Db, config *config.Config) *ChatWsHandler {
	return &ChatWsHandler{
		Config:         config,
		Db:             db,
		UserRepository: repositories.NewUserRepository(db),
		AuthService:    services.NewAuthService(config.Token),
	}
}

func (ChatWsHandler *ChatWsHandler) HandleWsConnection(w http.ResponseWriter, r *http.Request, u *websocket.Upgrader) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Token required", http.StatusUnauthorized)
		return
	}

	conn, err := u.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{
		conn:     conn,
		send:     make(chan []byte, 256),
		ID:       uuid.New(),
		Username: "anonymous",
	}

	serverState.AddUser(client)
	//hub.register <- client

	// Запускаем горутины для чтения и записи
	go client.writePump()
	go client.readPump()
}
