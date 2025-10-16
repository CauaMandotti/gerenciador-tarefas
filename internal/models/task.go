package models

// Estrutura que representa uma tarefa
type Tarefa struct {
	ID          int
	Titulo      string
	Descricao   string
	Concluida   bool
}