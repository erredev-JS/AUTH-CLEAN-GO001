package main

import (
	"fmt"
	"go-api/internal/http/handler"
	"go-api/internal/infra/db"
	"net/http"
)




func main() {
db.Connect()
http.HandleFunc("/v1/enterprises", func(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handler.CreateEnterprise(w, r)
	case http.MethodGet:
		handler.GetAllEnterprises(w, r)
	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
})
http.HandleFunc("/v1/enterprises/login", func(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handler.Login(w, r)
	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
})

fmt.Println("Servidor runneando en http://localhost:8000")
http.ListenAndServe(":8000", nil)
}
