package main

import (
	"chatplus/config"
	wsService "chatplus/internal/services/ws"
	"log"
	"time"
)

func main() {
	mainConf := config.LoadConfig()
	//db := db.NewDb(conf)

	// Конфигурация
	config := &wsService.Config{
		Host:            "0.0.0.0",
		Port:            "8000",
		MaxConnections:  1000,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		PingInterval:    30 * time.Second,
	}

	// Создаем и запускаем сервер
	server := wsService.NewWSServer(config, mainConf)

	if err := server.Run(); err != nil {
		log.Fatal("❌ Ошибка запуска сервера:", err)
	}
}
