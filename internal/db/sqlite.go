package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB(dataSourceName string) {
	var err error
	DB, err = sql.Open("sqlite3", dataSourceName)
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	createTable()
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS prompts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		content TEXT,
		price REAL,
		category TEXT,
		tags TEXT
	);`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

	// Добавим немного тестовых данных, если таблица пуста
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM prompts").Scan(&count)
	if count == 0 {
		insertTestData()
	}
}

func insertTestData() {
	prompts := []struct {
		title, desc, content, cat, tags string
		price                           float64
	}{
		{"Нейронный Перегруз", "Максимальная концентрация для кодинга в нейроинтерфейсе.", "Напишите высокопроизводительный сервер на Go...", "Программирование", "go,performance,cyber", 2500.00},
		{"Неоновые Тени", "Промпт для генерации атмосферных киберпанк-артов.", "Цифровое искусство, город киберпанка, неоновые огни, дождь...", "Искусство", "midjourney,neon,noir", 1200.50},
		{"Призрак Данных", "Скрытное проникновение в базы данных (этичный хакинг).", "Проанализируйте целевую сеть на наличие уязвимостей...", "Безопасность", "hacker,sql,ghost", 3500.00},
		{"Хромированное Сердце", "Написание эмоциональных диалогов для андроидов.", "Диалог между двумя киборгами о душе...", "Тексты", "android,emotion,story", 850.00},
	}

	for _, p := range prompts {
		_, err := DB.Exec("INSERT INTO prompts (title, description, content, price, category, tags) VALUES (?, ?, ?, ?, ?, ?)",
			p.title, p.desc, p.content, p.price, p.cat, p.tags)
		if err != nil {
			log.Printf("Error inserting test data: %v", err)
		}
	}
}
