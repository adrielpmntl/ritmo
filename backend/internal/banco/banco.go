package banco

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Conectar(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Migrar(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	_, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS migracoes_aplicadas (
		nome text PRIMARY KEY,
		aplicada_em timestamptz NOT NULL DEFAULT now()
	)`)
	if err != nil {
		return err
	}

	entradas, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var nomes []string
	for _, e := range entradas {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			nomes = append(nomes, e.Name())
		}
	}
	sort.Strings(nomes)

	for _, nome := range nomes {
		var existe bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM migracoes_aplicadas WHERE nome = $1)`, nome).Scan(&existe)
		if err != nil {
			return err
		}
		if existe {
			continue
		}
		conteudo, err := os.ReadFile(filepath.Join(dir, nome))
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(conteudo)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO migracoes_aplicadas (nome) VALUES ($1)`, nome)
			return err
		})
		if err != nil {
			return fmt.Errorf("migração %s: %w", nome, err)
		}
	}
	return nil
}
