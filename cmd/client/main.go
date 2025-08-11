package main

import (
	"log"

	"client-server/internal/client"
)

func main() {
	c := client.NewClient()
	
	if err := c.GetCotacao(); err != nil {
		log.Fatal("Erro ao obter cotação:", err)
	}
	
	log.Println("Cotação obtida e salva com sucesso!")
} 