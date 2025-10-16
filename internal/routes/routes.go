package routes

import (
	"gerenciador-tarefas/internal/handlers"
	"net/http"
)

// Define as rotas do servidor
func ConfigurarRotas() {
	http.HandleFunc("/", handlers.PaginaInicial)
	http.HandleFunc("/tarefas", handlers.ListarTarefas)
	http.HandleFunc("/nova", handlers.NovaTarefa)
	http.HandleFunc("/concluir", handlers.ConcluirTarefa)

	// Arquivos estáticos (CSS, JS, imagens)
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
}
