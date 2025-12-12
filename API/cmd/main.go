package main

import (
	"chatplus/config"
	"chatplus/internal/handlers"
	"chatplus/internal/middleware"
	"chatplus/internal/services"
	"chatplus/pkg/db"
	"chatplus/pkg/minio"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	conf := config.LoadConfig()
	db := db.NewDb(conf)
	minio, err := minio.NewMinio(conf)
	if err != nil {
		log.Fatal("Ошибка подключения к MinIO:", err)
	}

	chatHandler := handlers.NewChatHandler(db, minio)
	authHandler := handlers.NewAuthHandler(db, conf)
	authService := services.NewAuthService(conf.Token)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	// Router
	router.GET("/get-file", chatHandler.GetFile)

	router.GET("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)

	// Protected routes
	protected := router.Group("").Use(middleware.AuthMiddleware(authService))
	{
		router.GET("/user/:id", chatHandler.GetUser)
		protected.GET("/users", chatHandler.GetUsers)
		protected.GET("/profile", chatHandler.Profile)
		protected.POST("/profile/save", chatHandler.ProfileChange)

		router.GET("/chat/messages", chatHandler.GetMessages)
		router.GET("/chat/messages/:userId", chatHandler.GetMessagesForUser)
		router.POST("/chat/send", chatHandler.SendMessage)
	}

	// Start server
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
