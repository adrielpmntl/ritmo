package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"ritmo/internal/banco"
	"ritmo/internal/servidor"
)

func variavel(nome, padrao string) string {
	if valor := os.Getenv(nome); valor != "" {
		return valor
	}
	return padrao
}

func main() {
	url := variavel("BANCO_URL", "postgres://ritmo:ritmo@localhost:5432/ritmo?sslmode=disable")
	porta := variavel("PORTA", "8080")
	dirMigracoes := variavel("MIGRACOES_DIR", "migracoes")
	dirWeb := variavel("WEB_DIR", "web")

	ctx := context.Background()
	pool, err := banco.Conectar(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := banco.Migrar(ctx, pool, dirMigracoes); err != nil {
		log.Fatal(err)
	}

	log.Printf("Ritmo em http://localhost:%s", porta)
	log.Fatal(http.ListenAndServe(":"+porta, servidor.Novo(pool, dirWeb)))
}
