package ws

import (
	"chatplus/config"
	"chatplus/internal/middleware"
	"chatplus/internal/services"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Конфигурация сервера
type Config struct {
	Host            string        `json:"host"`
	Port            string        `json:"port"`
	MaxConnections  int           `json:"max_connections"`
	ReadBufferSize  int           `json:"read_buffer_size"`
	WriteBufferSize int           `json:"write_buffer_size"`
	PingInterval    time.Duration `json:"ping_interval"`
}

// WebSocket клиент
type Client struct {
	ID       string          `json:"id"`
	Username string          `json:"username"`
	Conn     *websocket.Conn `json:"-"`
	Send     chan []byte     `json:"-"`
}

// Сообщение
type Message struct {
	Type      string    `json:"type"`      // message, join, leave, system
	From      string    `json:"from"`      // ID отправителя
	To        string    `json:"to"`        // ID получателя (пусто = всем)
	Content   string    `json:"content"`   // содержимое
	Timestamp time.Time `json:"timestamp"` // время отправки
}

// WebSocket сервер
type WSServer struct {
	config      *Config
	clients     map[string]*Client
	clientsMu   sync.RWMutex
	broadcast   chan []byte
	register    chan *Client
	unregister  chan *Client
	upgrader    websocket.Upgrader
	ginEngine   *gin.Engine
	authService *services.AuthService
}

// Создание нового сервера
func NewWSServer(cfg *Config, mainConf *config.Config) *WSServer {
	return &WSServer{
		config:     cfg,
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  cfg.ReadBufferSize,
			WriteBufferSize: cfg.WriteBufferSize,
			CheckOrigin: func(r *http.Request) bool {
				return true // В продакшене нужно проверять origin!
			},
		},
		ginEngine:   gin.Default(),
		authService: services.NewAuthService(mainConf.Token),
	}
}

// Запуск сервера
func (s *WSServer) Run() error {
	// Запускаем обработчик событий в отдельной горутине
	go s.runHub()

	// Настраиваем маршруты Gin
	s.setupRoutes()

	// Запускаем Gin сервер
	addr := s.config.Host + ":" + s.config.Port
	log.Printf("🚀 WebSocket сервер запущен на %s", addr)
	return s.ginEngine.Run(addr)
}

// Обработчик событий (хаб)
func (s *WSServer) runHub() {
	for {
		select {
		case client := <-s.register:
			s.registerClient(client)

		case client := <-s.unregister:
			s.unregisterClient(client)

		case message := <-s.broadcast:
			s.broadcastMessage(message)
		}
	}
}

// Регистрация клиента
func (s *WSServer) registerClient(client *Client) {
	s.clientsMu.Lock()
	s.clients[client.ID] = client
	s.clientsMu.Unlock()

	log.Printf("✅ Пользователь %s подключился (ID: %s)", client.Username, client.ID[:8])

	// Отправляем уведомление о подключении
	systemMsg := Message{
		Type:      "system",
		Content:   client.Username + " присоединился к чату",
		Timestamp: time.Now(),
	}
	s.broadcastToAll(systemMsg)

	// Отправляем текущий список пользователей
	s.sendUserList(client)
}

// Удаление клиента
func (s *WSServer) unregisterClient(client *Client) {
	s.clientsMu.Lock()
	if _, ok := s.clients[client.ID]; ok {
		delete(s.clients, client.ID)
		close(client.Send)

		log.Printf("❌ Пользователь %s отключился (ID: %s)", client.Username, client.ID[:8])

		// Отправляем уведомление об отключении
		systemMsg := Message{
			Type:      "system",
			Content:   client.Username + " покинул чат",
			Timestamp: time.Now(),
		}
		s.broadcastToAll(systemMsg)
	}
	s.clientsMu.Unlock()
}

// Отправка сообщения всем клиентам
func (s *WSServer) broadcastToAll(msg Message) {
	data, _ := json.Marshal(msg)
	s.broadcastMessage(data)
}

// Рассылка сообщения
func (s *WSServer) broadcastMessage(message []byte) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()

	for _, client := range s.clients {
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(s.clients, client.ID)
		}
	}
}

// Отправка сообщения конкретному клиенту
func (s *WSServer) sendToClient(clientID string, message Message) bool {
	s.clientsMu.RLock()
	client, exists := s.clients[clientID]
	s.clientsMu.RUnlock()

	if !exists {
		return false
	}

	data, _ := json.Marshal(message)
	select {
	case client.Send <- data:
		return true
	default:
		return false
	}
}

// Отправка списка пользователей
func (s *WSServer) sendUserList(toClient *Client) {
	s.clientsMu.RLock()
	users := make([]map[string]string, 0, len(s.clients))

	for _, client := range s.clients {
		users = append(users, map[string]string{
			"id":       client.ID,
			"username": client.Username,
		})
	}
	s.clientsMu.RUnlock()

	msg := Message{
		Type:      "user_list",
		Content:   "Список пользователей",
		Timestamp: time.Now(),
	}

	// Добавляем список пользователей к сообщению
	msgData := map[string]interface{}{
		"type":      msg.Type,
		"content":   msg.Content,
		"timestamp": msg.Timestamp,
		"users":     users,
	}

	data, _ := json.Marshal(msgData)
	toClient.Send <- data
}

// Настройка маршрутов Gin
func (s *WSServer) setupRoutes() {
	// WebSocket endpoint
	s.ginEngine.GET("/ws", middleware.AuthMiddleware(s.authService), func(c *gin.Context) {
		s.handleWebSocket(c)
	})

	// API endpoint для отправки сообщения
	s.ginEngine.POST("/api/send", func(c *gin.Context) {
		s.handleAPISend(c)
	})

	// API endpoint для получения списка пользователей
	s.ginEngine.GET("/api/users", func(c *gin.Context) {
		s.handleAPIUsers(c)
	})
}

// Обработчик WebSocket
func (s *WSServer) handleWebSocket(c *gin.Context) {
	// Проверяем максимальное количество подключений
	s.clientsMu.RLock()
	if len(s.clients) >= s.config.MaxConnections {
		s.clientsMu.RUnlock()
		c.JSON(429, gin.H{"error": "Превышено максимальное количество подключений"})
		return
	}
	s.clientsMu.RUnlock()

	// Получаем имя пользователя из query параметров
	userId, _ := c.Get("userID")
	userName, _ := c.Get("username")

	// Обновляем соединение до WebSocket
	conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("❌ Ошибка обновления соединения: %v", err)
		return
	}

	// Создаем клиента
	client := &Client{
		ID:       userId.(string),
		Username: userName.(string),
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}

	// Регистрируем клиента
	s.register <- client

	// Запускаем горутины для чтения/записи
	go s.writePump(client)
	go s.readPump(client)
}

// Обработчик чтения сообщений от клиента
func (s *WSServer) readPump(client *Client) {
	defer func() {
		s.unregister <- client
		client.Conn.Close()
	}()

	for {
		_, rawMessage, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure) {
				log.Printf("⚠️  Ошибка чтения: %v", err)
			}
			break
		}

		// Парсим сообщение
		var msg Message
		if err := json.Unmarshal(rawMessage, &msg); err != nil {
			log.Printf("❌ Ошибка парсинга сообщения: %v", err)
			continue
		}

		msg.From = client.ID
		msg.Timestamp = time.Now()

		// Обрабатываем в зависимости от типа
		switch msg.Type {
		case "message":
			if msg.To == "" {
				// Широковещательное сообщение
				s.broadcastToAll(msg)
			} else {
				// Приватное сообщение
				privateMsg := Message{
					Type:      "private",
					From:      client.Username,
					To:        msg.To,
					Content:   msg.Content,
					Timestamp: time.Now(),
				}

				// Отправляем получателю
				if !s.sendToClient(msg.To, privateMsg) {
					// Если получатель не найден, сообщаем отправителю
					errorMsg := Message{
						Type:      "error",
						Content:   "Пользователь не найден",
						Timestamp: time.Now(),
					}
					s.sendToClient(client.ID, errorMsg)
				}
			}

		case "ping":
			// Ответ на ping
			pongMsg := Message{
				Type:      "pong",
				Timestamp: time.Now(),
			}
			s.sendToClient(client.ID, pongMsg)
		}
	}
}

// Обработчик отправки сообщений клиенту
func (s *WSServer) writePump(client *Client) {
	ticker := time.NewTicker(s.config.PingInterval)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				// Канал закрыт
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			// Отправляем ping для поддержания соединения
			pingMsg := Message{
				Type:      "ping",
				Timestamp: time.Now(),
			}
			data, _ := json.Marshal(pingMsg)
			if err := client.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}
}

// API: Отправка сообщения через HTTP
func (s *WSServer) handleAPISend(c *gin.Context) {
	var request struct {
		To      string `json:"to" binding:"required"`
		Message string `json:"message" binding:"required"`
		From    string `json:"from" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "Неверный запрос: " + err.Error()})
		return
	}

	msg := Message{
		Type:      "system",
		From:      request.From,
		To:        request.To,
		Content:   request.Message,
		Timestamp: time.Now(),
	}

	if request.To == "all" {
		s.broadcastToAll(msg)
		c.JSON(200, gin.H{"status": "broadcast_sent"})
	} else {
		if s.sendToClient(request.To, msg) {
			c.JSON(200, gin.H{"status": "sent"})
		} else {
			c.JSON(404, gin.H{"error": "Пользователь не найден"})
		}
	}
}

// API: Список пользователей
func (s *WSServer) handleAPIUsers(c *gin.Context) {
	s.clientsMu.RLock()
	users := make([]map[string]string, 0, len(s.clients))

	for _, client := range s.clients {
		users = append(users, map[string]string{
			"id":       client.ID,
			"username": client.Username,
		})
	}
	s.clientsMu.RUnlock()

	c.JSON(200, gin.H{
		"users":     users,
		"total":     len(users),
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// Генератор ID
func generateID() string {
	return time.Now().Format("20060102150405") + "_" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := range result {
		result[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(result)
}
