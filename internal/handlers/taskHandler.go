package handlers

import (
	"gerenciador-tarefas/internal/models"
	"html/template"
	"net/http"
	"strconv"
)

var tarefas []models.Tarefa
var contadorID int = 1

// Função para exibir a página inicial
func PaginaInicial(w http.ResponseWriter, r *http.Request) {
	t, _ := template.ParseFiles("templates/index.html", "templates/components/header.html", "templates/components/footer.html")
	t.Execute(w, nil)
}

// Função para exibir a lista de tarefas
func ListarTarefas(w http.ResponseWriter, r *http.Request) {
	t, _ := template.ParseFiles("templates/listar_tarefas.html", "templates/components/header.html", "templates/components/footer.html")
	t.Execute(w, tarefas)
}

// Função para exibir o formulário de nova tarefa
func NovaTarefa(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		t, _ := template.ParseFiles("templates/nova_tarefa.html", "templates/components/header.html", "templates/components/footer.html")
		t.Execute(w, nil)
		return
	}

	// Se o método for POST, salva a nova tarefa
	titulo := r.FormValue("titulo")
	descricao := r.FormValue("descricao")

	novaTarefa := models.Tarefa{
		ID:        contadorID,
		Titulo:    titulo,
		Descricao: descricao,
		Concluida: false,
	}

	contadorID++
	tarefas = append(tarefas, novaTarefa)

	http.Redirect(w, r, "/tarefas", http.StatusSeeOther)
}

// Função para marcar uma tarefa como concluída
func ConcluirTarefa(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	for i := range tarefas {
		if tarefas[i].ID == id {
			tarefas[i].Concluida = true
			break
		}
	}
	http.Redirect(w, r, "/tarefas", http.StatusSeeOther)
}
