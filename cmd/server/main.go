package main

import (
	"gerenciador-tarefas/internal/routes"
	"log"
	"net/http"
)

func main() {
	routes.ConfigurarRotas()
	log.Println("Servidor iniciado em http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
