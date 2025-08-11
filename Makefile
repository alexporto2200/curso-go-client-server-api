.PHONY: build-server build-client run-server run-client clean deps

# Baixar dependências
deps:
	go mod tidy
	go mod download

# Compilar servidor
build-server:
	go build -o bin/server cmd/server/main.go

# Compilar cliente
build-client:
	go build -o bin/client cmd/client/main.go

# Executar servidor
run-server:
	go run cmd/server/main.go

# Executar cliente
run-client:
	go run cmd/client/main.go

# Limpar arquivos gerados
clean:
	rm -rf bin/
	rm -f cotacao.txt
	rm -f cotacoes.db
