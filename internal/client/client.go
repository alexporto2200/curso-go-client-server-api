package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Client struct {
	baseURL string
}

type CotacaoResponse struct {
	Bid string `json:"bid"`
}

func NewClient() *Client {
	return &Client{
		baseURL: "http://localhost:8080",
	}
}

func (c *Client) GetCotacao() error {
	// Contexto com timeout de 300ms
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Criar requisição HTTP
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/cotacao", nil)
	if err != nil {
		return fmt.Errorf("erro ao criar requisição: %w", err)
	}

	// Fazer a requisição
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao fazer requisição: %w", err)
	}
	defer resp.Body.Close()

	// Verificar status da resposta
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erro na resposta do servidor: %s - %s", resp.Status, string(body))
	}

	// Ler e decodificar resposta
	var cotacao CotacaoResponse
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		return fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	// Salvar no arquivo
	if err := c.saveToFile(cotacao.Bid); err != nil {
		return fmt.Errorf("erro ao salvar arquivo: %w", err)
	}

	return nil
}

func (c *Client) saveToFile(bid string) error {
	content := fmt.Sprintf("Dólar: %s", bid)

	if err := os.WriteFile("cotacao.txt", []byte(content), 0644); err != nil {
		return fmt.Errorf("erro ao escrever arquivo: %w", err)
	}

	log.Printf("Cotação salva no arquivo: %s", bid)
	return nil
}
