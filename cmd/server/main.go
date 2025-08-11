package main

import (
	"log"
	"net/http"

	"client-server/internal/server"
)

func main() {
	srv := server.NewServer()
	
	log.Println("Servidor iniciando na porta 8080...")
	if err := http.ListenAndServe(":8080", srv); err != nil {
		log.Fatal("Erro ao iniciar servidor:", err)
	}
} 