package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

// Nesse desafio do curso de GO na DIO.me, vou criar um API Rest completo com os verbos HTTP
// GET, POST, PUT e DELETE
// Esse API Rest vai guardar dados de clientes

// No desafio dar como dica o uso do pacote gorilla mux para criar as rotas do API Rest
// go get -u github.com/gorilla/mux

// Estrutura do cliente
type Cliente struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Telefone string `json:"telefone"`
}

// Slice para armazenar os clientes em memória
var clientes []Cliente

// Logger simples com prefixo
var logger = log.New(os.Stdout, "[API] ", log.Ldate|log.Ltime)

func main() {
	// Criando o router do Gorilla Mux
	router := mux.NewRouter()
	// Definindo as rotas para os verbos HTTP
	router.HandleFunc("/clientes", getClientes).Methods("GET")
	router.HandleFunc("/clientes", createCliente).Methods("POST")
	router.HandleFunc("/clientes/{id}", updateCliente).Methods("PUT")
	router.HandleFunc("/clientes/{id}", deleteCliente).Methods("DELETE")

	logger.Println("Servidor iniciado na porta 8080") // Iniciando o servidor HTTP
	if err := http.ListenAndServe(":8080", router); err != nil {
		logger.Fatal("Erro ao iniciar o servidor:", err)
	}
}

// Handlers para cada verbo HTTP
func getClientes(w http.ResponseWriter, r *http.Request) {
	logger.Println("GET /clientes - listando", len(clientes), "clientes")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

// Handler para criar um novo cliente
func createCliente(w http.ResponseWriter, r *http.Request) {
	var cliente Cliente
	if err := json.NewDecoder(r.Body).Decode(&cliente); err != nil {
		logger.Println("Erro ao decodificar cliente:", err)
		http.Error(w, "Body inválido", http.StatusBadRequest)
		return
	}
	clientes = append(clientes, cliente)
	logger.Println("POST /clientes - cliente criado:", cliente.Nome)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cliente)
}

// Handler para atualizar um cliente existente
func updateCliente(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	for index, item := range clientes {
		if item.ID == params["id"] {
			clientes = append(clientes[:index], clientes[index+1:]...)
			var cliente Cliente
			if err := json.NewDecoder(r.Body).Decode(&cliente); err != nil {
				logger.Println("Erro ao decodificar cliente:", err)
				http.Error(w, "Body inválido", http.StatusBadRequest)
				return
			}
			cliente.ID = params["id"]
			clientes = append(clientes, cliente)
			logger.Println("PUT /clientes/"+params["id"]+" - cliente atualizado:", cliente.Nome)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cliente)
			return
		}
	}
	logger.Println("PUT /clientes/" + params["id"] + " - cliente não encontrado")
	http.Error(w, "Cliente não encontrado", http.StatusNotFound)
}

// Handler para deletar um cliente existente
func deleteCliente(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	for index, item := range clientes {
		if item.ID == params["id"] {
			clientes = append(clientes[:index], clientes[index+1:]...)
			logger.Println("DELETE /clientes/" + params["id"] + " - cliente removido")
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	logger.Println("DELETE /clientes/" + params["id"] + " - cliente não encontrado")
	http.Error(w, "Cliente não encontrado", http.StatusNotFound)
}
