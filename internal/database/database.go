package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"client-server/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	db *sql.DB
}

func NewDatabase() *Database {
	db, err := sql.Open("sqlite3", "./cotacoes.db")
	if err != nil {
		log.Fatal("Erro ao abrir banco de dados:", err)
	}

	// Criar tabela se não existir
	if err := createTable(db); err != nil {
		log.Fatal("Erro ao criar tabela:", err)
	}

	return &Database{db: db}
}

func createTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		ask TEXT NOT NULL,
		timestamp DATETIME NOT NULL
	);`

	_, err := db.Exec(query)
	return err
}

func (d *Database) SaveCotacao(ctx context.Context, cotacao *models.Cotacao) error {
	query := `INSERT INTO cotacoes (bid, ask, timestamp) VALUES (?, ?, ?)`

	_, err := d.db.ExecContext(ctx, query, cotacao.Bid, cotacao.Ask, time.Now())
	if err != nil {
		return fmt.Errorf("erro ao salvar cotação: %w", err)
	}

	return nil
}

func (d *Database) Close() error {
	return d.db.Close()
}
