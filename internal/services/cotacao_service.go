package services

import (
	"client-server/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CotacaoService struct {
	baseURL string
}

func NewCotacaoService() *CotacaoService {
	return &CotacaoService{
		baseURL: "https://economia.awesomeapi.com.br/json/last/USD-BRL",
	}
}

func (s *CotacaoService) GetCotacao(ctx context.Context) (*models.Cotacao, error) {
	// Criar requisição HTTP com contexto
	req, err := http.NewRequestWithContext(ctx, "GET", s.baseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	// Fazer a requisição
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer requisição: %w", err)
	}
	defer resp.Body.Close()

	// Verificar status da resposta
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro na resposta da API: %s - %s", resp.Status, string(body))
	}

	// Ler e decodificar resposta
	var cotacaoResponse models.CotacaoResponse
	if err := json.NewDecoder(resp.Body).Decode(&cotacaoResponse); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return &cotacaoResponse.USDBRL, nil
}
