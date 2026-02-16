package main

import (
	"cyberpunk-store/internal/db"
	"cyberpunk-store/internal/handlers"
	"log"
	"net/http"
)

func main() {
	// Инициализация БД
	db.InitDB("./store.db")

	// Статические файлы
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Роуты
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/prompts", handlers.PromptsHandler)
	http.HandleFunc("/prompt", handlers.PromptDetailHandler)
	http.HandleFunc("/cart/add", handlers.AddToCartHandler)
	http.HandleFunc("/cart/decrease", handlers.DecreaseCartHandler)
	http.HandleFunc("/cart/remove", handlers.RemoveFromCartHandler)
	http.HandleFunc("/cart", handlers.CartHandler)

	log.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
