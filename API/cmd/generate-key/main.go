package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
)

func main() {
	// Генерируем случайный ключ
	key := generateRandomKey(64) // 64 bytes = 512 bits

	fmt.Println("🔐 Сгенерированный JWT секрет:")
	fmt.Println(key)
}

func generateRandomKey(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		log.Fatal("Ошибка генерации случайного ключа:", err)
	}
	return base64.URLEncoding.EncodeToString(bytes)
}
