package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Teytud/inventario-api/internal/repository/mysql"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("no encontré el .env: ", err)
	}

	db, err := mysql.Open(os.Getenv("DB_DSN"))
	if err != nil {
		log.Fatal("no conecté con la base: ", err)
	}
	defer db.Close()
	log.Println("Conectado a MariaDB")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Println("API en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}