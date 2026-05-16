package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"market-project/models"
)

var DB *sql.DB


func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}


func CategoriesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		GetCategories(w, r)

	case http.MethodPost:
		CreateCategory(w, r)

	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query("SELECT id, name FROM categories")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var cats []models.Category

	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cats = append(cats, c)
	}

	sendJSON(w, http.StatusOK, cats)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var c models.Category

	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if c.Name == "" {
		http.Error(w, "Название обязательно", http.StatusBadRequest)
		return
	}

	_, err := DB.Exec("INSERT INTO categories (name) VALUES (?)", c.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusCreated, map[string]string{
		"message": "Категория создана",
	})
}


func HandleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		GetItems(w, r)

	case http.MethodPost:
		CreateItem(w, r)

	case http.MethodDelete:
		DeleteItem(w, r)

	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func GetItems(w http.ResponseWriter, r *http.Request) {
	catID := r.URL.Query().Get("category_id")

	if catID == "" {
		http.Error(w, "Параметр category_id обязателен", http.StatusBadRequest)
		return
	}

	rows, err := DB.Query("SELECT id, category_id, name, price FROM items WHERE category_id = ?", catID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.Item

	for rows.Next() {
		var i models.Item
		if err := rows.Scan(&i.ID, &i.CategoryID, &i.Name, &i.Price); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items = append(items, i)
	}

	sendJSON(w, http.StatusOK, items)
}

func CreateItem(w http.ResponseWriter, r *http.Request) {
	var i models.Item

	if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if i.Name == "" || i.Price <= 0 || i.CategoryID <= 0 {
		http.Error(w, "Заполните все поля корректно", http.StatusBadRequest)
		return
	}

	_, err := DB.Exec(
		"INSERT INTO items (category_id, name, price) VALUES (?, ?, ?)",
		i.CategoryID, i.Name, i.Price,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusCreated, map[string]string{
		"message": "Товар успешно добавлен",
	})
}

func DeleteItem(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "Параметр id обязателен", http.StatusBadRequest)
		return
	}

	_, err := DB.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusOK, map[string]string{
		"message": "Товар успешно удален",
	})
}