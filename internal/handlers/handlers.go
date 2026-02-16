package handlers

import (
	"cyberpunk-store/internal/db"
	"cyberpunk-store/internal/models"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

// Простая корзина в памяти для примера
var Cart = make(map[int]int)

var funcMap = template.FuncMap{
	"multiply": func(a, b float64) float64 {
		return a * b
	},
	"float64": func(a int) float64 {
		return float64(a)
	},
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("layout").Funcs(funcMap).ParseFiles("templates/index.html", "templates/layout.html"))

	// Получаем промпты
	rows, err := db.DB.Query("SELECT id, title, description, price, category, tags FROM prompts")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var prompts []models.Prompt
	for rows.Next() {
		var p models.Prompt
		rows.Scan(&p.ID, &p.Title, &p.Description, &p.Price, &p.Category, &p.Tags)
		prompts = append(prompts, p)
	}

	// Получаем уникальные категории для фильтров
	catRows, err := db.DB.Query("SELECT DISTINCT category FROM prompts")
	if err == nil {
		defer catRows.Close()
	}
	var categories []string
	for catRows.Next() {
		var c string
		catRows.Scan(&c)
		categories = append(categories, c)
	}

	data := struct {
		Prompts    []models.Prompt
		Categories []string
	}{
		Prompts:    prompts,
		Categories: categories,
	}

	tmpl.ExecuteTemplate(w, "layout", data)
}

func PromptsHandler(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	query := "SELECT id, title, description, price, category, tags FROM prompts"
	var args []interface{}

	if category != "" && category != "All" {
		query += " WHERE category = ?"
		args = append(args, category)
	}

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var prompts []models.Prompt
	for rows.Next() {
		var p models.Prompt
		rows.Scan(&p.ID, &p.Title, &p.Description, &p.Price, &p.Category, &p.Tags)
		prompts = append(prompts, p)
	}

	tmpl := template.Must(template.New("prompts.html").Funcs(funcMap).ParseFiles("templates/prompts.html"))
	tmpl.Execute(w, prompts)
}

func PromptDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	var p models.Prompt
	err := db.DB.QueryRow("SELECT id, title, description, content, price, category, tags FROM prompts WHERE id = ?", id).
		Scan(&p.ID, &p.Title, &p.Description, &p.Content, &p.Price, &p.Category, &p.Tags)
	if err != nil {
		http.Error(w, "Prompt not found", http.StatusNotFound)
		return
	}

	tmpl := template.Must(template.New("modal.html").Funcs(funcMap).ParseFiles("templates/modal.html"))
	tmpl.Execute(w, p)
}

func AddToCartHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	Cart[id]++

	// Если запрос пришел из корзины, возвращаем обновленную корзину
	if r.Header.Get("HX-Target") == "cart-container" {
		CartHandler(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "%d", len(Cart))
}

func DecreaseCartHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	if Cart[id] > 1 {
		Cart[id]--
	} else {
		delete(Cart, id)
	}
	CartHandler(w, r)
}

func RemoveFromCartHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	delete(Cart, id)
	CartHandler(w, r)
}

func CartHandler(w http.ResponseWriter, r *http.Request) {
	var cartItems []struct {
		models.Prompt
		Count int
	}
	var total float64

	for id, count := range Cart {
		var p models.Prompt
		err := db.DB.QueryRow("SELECT id, title, price FROM prompts WHERE id = ?", id).
			Scan(&p.ID, &p.Title, &p.Price)
		if err == nil {
			cartItems = append(cartItems, struct {
				models.Prompt
				Count int
			}{p, count})
			total += p.Price * float64(count)
		}
	}

	data := struct {
		Items []struct {
			models.Prompt
			Count int
		}
		Total float64
	}{
		Items: cartItems,
		Total: total,
	}

	tmpl := template.Must(template.New("cart.html").Funcs(funcMap).ParseFiles("templates/cart.html"))
	tmpl.Execute(w, data)
}
