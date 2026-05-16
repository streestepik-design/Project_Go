package main

import (
	"database/sql"
	"log"
	"net/http"

	"market-project/handlers"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	var err error

	handlers.DB, err = sql.Open("sqlite3", "./market.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД: ", err)
	}
	defer handlers.DB.Close()

	_, err = handlers.DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatal(err)
	}

	createTables(handlers.DB)


	http.HandleFunc("/api/categories", handlers.CategoriesHandler)
	http.HandleFunc("/api/items", handlers.HandleItems)


	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)


	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}


func createTables(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category_id INTEGER,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
	);
	`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Ошибка создания таблиц: ", err)
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	if count == 0 {
		_, err := db.Exec(`
			INSERT INTO categories (name)
			VALUES ('Ноутбуки'), ('Смартфоны'), ('Аксессуары');
		`)
		if err != nil {
			log.Fatal(err)
		}

		log.Println("Стартовые категории добавлены!")
	}
}