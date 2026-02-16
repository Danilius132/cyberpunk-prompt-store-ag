package models

type Prompt struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Content     string  `json:"content"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	Tags        string  `json:"tags"` // Храним как строку через запятую для простоты
}
