package ws

import (
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	ID       uuid.UUID
	Username string
}

func (c *Client) ReadPump() {
	defer func() {
		serverState.RemoveUser(c)
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Ошибка: %v", err)
			}
			break
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err == nil {
			if cmd, ok := msg["type"].(string); ok {
				switch cmd {
				case "MESSAGE":
					fmt.Println("ITS MESSAGE")
					fmt.Println(serverState.connectedUsers)

					continue
				}
			}
		}

		log.Printf("Получено сообщение: %s", message)
		//hub.broadcast <- message
	}
}

func (c *Client) WritePump() {
	defer func() {
		c.conn.Close()
	}()

	for {
		message, ok := <-c.send
		if !ok {
			c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}

		err := c.conn.WriteJSON(message)
		if err != nil {
			return
		}
	}
}
