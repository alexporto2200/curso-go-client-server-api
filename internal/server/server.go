package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
	"client-server/internal/database"
	"client-server/internal/services"
)

type Server struct {
	db      *database.Database
	service *services.CotacaoService
}

func NewServer() *Server {
	db := database.NewDatabase()
	service := services.NewCotacaoService()
	
	return &Server{
		db:      db,
		service: service,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/cotacao" && r.Method == http.MethodGet {
		s.handleCotacao(w, r)
		return
	}
	
	http.NotFound(w, r)
}

func (s *Server) handleCotacao(w http.ResponseWriter, r *http.Request) {
	// Contexto com timeout de 200ms para a API externa
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancel()
	
	// Obter cotação da API externa
	cotacao, err := s.service.GetCotacao(ctx)
	if err != nil {
		log.Printf("Erro ao obter cotação: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}
	
	// Contexto com timeout de 10ms para salvar no banco
	dbCtx, dbCancel := context.WithTimeout(r.Context(), 10*time.Millisecond)
	defer dbCancel()
	
	// Salvar no banco de dados
	if err := s.db.SaveCotacao(dbCtx, cotacao); err != nil {
		log.Printf("Erro ao salvar cotação no banco: %v", err)
		// Continua mesmo com erro no banco, retorna a cotação
	}
	
	// Retornar apenas o valor bid
	response := map[string]string{
		"bid": cotacao.Bid,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
} 