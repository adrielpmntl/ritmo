package tarefas

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ritmo/internal/metas"
)

type consultor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func carregarTarefas(ctx context.Context, c consultor, id int64) ([]*tarefaBanco, error) {
	linhas, err := c.Query(ctx, `
		SELECT id, nome, tipo, registro, unidade, prazo, concluida_em, criada_em
		FROM tarefas
		WHERE excluida_em IS NULL AND ($1::bigint = 0 OR id = $1)
		ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	var lista []*tarefaBanco
	porID := map[int64]*tarefaBanco{}
	var ids []int64
	for linhas.Next() {
		t := &tarefaBanco{}
		var unidade *string
		if err := linhas.Scan(&t.ID, &t.Nome, &t.Tipo, &t.Registro, &unidade, &t.Prazo, &t.ConcluidaEm, &t.CriadaEm); err != nil {
			linhas.Close()
			return nil, err
		}
		if unidade != nil {
			t.Unidade = *unidade
		}
		lista = append(lista, t)
		porID[t.ID] = t
		ids = append(ids, t.ID)
	}
	linhas.Close()
	if err := linhas.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return lista, nil
	}

	linhas, err = c.Query(ctx, `
		SELECT tarefa_id, dias, vigente_desde
		FROM dias_fixos_versoes
		WHERE tarefa_id = ANY($1)
		ORDER BY vigente_desde, id`, ids)
	if err != nil {
		return nil, err
	}
	for linhas.Next() {
		var tarefaID int64
		var dias []int16
		var v metas.VersaoDias
		if err := linhas.Scan(&tarefaID, &dias, &v.VigenteDesde); err != nil {
			linhas.Close()
			return nil, err
		}
		for _, d := range dias {
			v.Dias = append(v.Dias, int(d))
		}
		porID[tarefaID].Versoes = append(porID[tarefaID].Versoes, v)
	}
	linhas.Close()
	if err := linhas.Err(); err != nil {
		return nil, err
	}

	linhas, err = c.Query(ctx, `
		SELECT id, tarefa_id, tipo, valor, valor_inicial, data_inicial, data_final, vigente_desde, vigente_ate
		FROM metas
		WHERE tarefa_id = ANY($1)
		ORDER BY vigente_desde, id`, ids)
	if err != nil {
		return nil, err
	}
	for linhas.Next() {
		var tarefaID int64
		var m metaBanco
		if err := linhas.Scan(&m.ID, &tarefaID, &m.Tipo, &m.Valor, &m.ValorInicial, &m.DataInicial, &m.DataFinal, &m.VigenteDesde, &m.VigenteAte); err != nil {
			linhas.Close()
			return nil, err
		}
		porID[tarefaID].Metas = append(porID[tarefaID].Metas, m)
	}
	linhas.Close()
	return lista, linhas.Err()
}

func carregarTarefa(ctx context.Context, c consultor, id int64) (*tarefaBanco, error) {
	lista, err := carregarTarefas(ctx, c, id)
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return lista[0], nil
}

func carregarRegistros(ctx context.Context, c consultor, ids []int64) (map[int64]metas.Registros, error) {
	resultado := map[int64]metas.Registros{}
	if len(ids) == 0 {
		return resultado, nil
	}
	linhas, err := c.Query(ctx, `
		SELECT tarefa_id, data, sum(valor)
		FROM registros
		WHERE tarefa_id = ANY($1)
		GROUP BY tarefa_id, data`, ids)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	for linhas.Next() {
		var tarefaID int64
		var data time.Time
		var soma float64
		if err := linhas.Scan(&tarefaID, &data, &soma); err != nil {
			return nil, err
		}
		if resultado[tarefaID] == nil {
			resultado[tarefaID] = metas.Registros{}
		}
		resultado[tarefaID][metas.FormatarData(data)] = soma
	}
	return resultado, linhas.Err()
}

func idsDe(lista []*tarefaBanco) []int64 {
	ids := make([]int64, len(lista))
	for i, t := range lista {
		ids[i] = t.ID
	}
	return ids
}

func inserirMeta(ctx context.Context, c consultor, tarefaID int64, m *metas.Meta, hoje time.Time) error {
	_, err := c.Exec(ctx, `
		INSERT INTO metas (tarefa_id, tipo, valor, valor_inicial, data_inicial, data_final, vigente_desde)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		tarefaID, m.Tipo, m.Valor, m.ValorInicial, m.DataInicial, m.DataFinal, metas.InicioDoMes(hoje))
	return err
}

func fecharMeta(ctx context.Context, c consultor, m *metaBanco, hoje time.Time) error {
	fim := metas.InicioDoMes(hoje).AddDate(0, 0, -1)
	if fim.Before(m.VigenteDesde) {
		_, err := c.Exec(ctx, `DELETE FROM metas WHERE id = $1`, m.ID)
		return err
	}
	_, err := c.Exec(ctx, `UPDATE metas SET vigente_ate = $2 WHERE id = $1`, m.ID, fim)
	return err
}

func aplicarMeta(ctx context.Context, c consultor, tarefaID int64, atual *metaBanco, nova *metas.Meta, hoje time.Time) error {
	if atual == nil {
		if nova == nil {
			return nil
		}
		return inserirMeta(ctx, c, tarefaID, nova, hoje)
	}
	if nova == nil || nova.Tipo != atual.Tipo {
		if err := fecharMeta(ctx, c, atual, hoje); err != nil {
			return err
		}
		if nova == nil {
			return nil
		}
		return inserirMeta(ctx, c, tarefaID, nova, hoje)
	}
	if nova.Tipo == metas.MetaLonga {
		_, err := c.Exec(ctx, `
			UPDATE metas SET valor = $2, valor_inicial = $3, data_inicial = $4, data_final = $5
			WHERE id = $1`,
			atual.ID, nova.Valor, nova.ValorInicial, nova.DataInicial, nova.DataFinal)
		return err
	}
	if nova.Valor == atual.Valor {
		return nil
	}
	if !atual.VigenteDesde.Before(metas.InicioDoMes(hoje)) {
		_, err := c.Exec(ctx, `UPDATE metas SET valor = $2 WHERE id = $1`, atual.ID, nova.Valor)
		return err
	}
	if err := fecharMeta(ctx, c, atual, hoje); err != nil {
		return err
	}
	return inserirMeta(ctx, c, tarefaID, nova, hoje)
}

func mesmosDias(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func aplicarDias(ctx context.Context, c consultor, t *tarefaBanco, dias []int, hoje time.Time) error {
	if t.Tipo != metas.TipoDiasFixos || mesmosDias(metas.DiasEm(t.Versoes, hoje), dias) {
		return nil
	}
	diasBanco := make([]int16, len(dias))
	for i, d := range dias {
		diasBanco[i] = int16(d)
	}
	if n := len(t.Versoes); n > 0 && t.Versoes[n-1].VigenteDesde.Equal(hoje) {
		if n > 1 && mesmosDias(t.Versoes[n-2].Dias, dias) {
			_, err := c.Exec(ctx, `
				DELETE FROM dias_fixos_versoes
				WHERE tarefa_id = $1 AND vigente_desde = $2`, t.ID, hoje)
			return err
		}
		_, err := c.Exec(ctx, `
			UPDATE dias_fixos_versoes SET dias = $3
			WHERE tarefa_id = $1 AND vigente_desde = $2`, t.ID, hoje, diasBanco)
		return err
	}
	_, err := c.Exec(ctx, `
		INSERT INTO dias_fixos_versoes (tarefa_id, dias, vigente_desde)
		VALUES ($1, $2, $3)`, t.ID, diasBanco, hoje)
	return err
}

func atualizarDataFinalDaMeta(ctx context.Context, c consultor, tarefaID int64, prazo *time.Time) error {
	if prazo == nil {
		return nil
	}
	_, err := c.Exec(ctx, `
		UPDATE metas SET data_final = $2
		WHERE tarefa_id = $1 AND vigente_ate IS NULL AND tipo = 'longa'`, tarefaID, *prazo)
	return err
}
