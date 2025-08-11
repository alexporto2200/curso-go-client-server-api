package models

import "time"

// Cotacao representa a estrutura da cotação da API externa
type Cotacao struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

// CotacaoResponse representa a resposta da API externa
type CotacaoResponse struct {
	USDBRL Cotacao `json:"USDBRL"`
}

// CotacaoDB representa a estrutura para salvar no banco de dados
type CotacaoDB struct {
	ID        int64     `json:"id"`
	Bid       string    `json:"bid"`
	Ask       string    `json:"ask"`
	Timestamp time.Time `json:"timestamp"`
}
