package tarefas

import (
	"math"
	"sort"
	"strings"
	"time"

	"ritmo/internal/metas"
)

type erroValidacao string

func (e erroValidacao) Error() string {
	return string(e)
}

type tarefaValida struct {
	Nome     string
	Tipo     string
	Registro string
	Unidade  string
	Dias     []int
	Prazo    *time.Time
	Meta     *metas.Meta
}

func lerDataOpcional(texto *string, mensagem string) (*time.Time, error) {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil, nil
	}
	data, err := metas.LerData(strings.TrimSpace(*texto))
	if err != nil {
		return nil, erroValidacao(mensagem)
	}
	return &data, nil
}

func numeroValido(valor float64) bool {
	return !math.IsNaN(valor) && !math.IsInf(valor, 0)
}

func mesmaData(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func validarTarefa(e entradaTarefa, hoje time.Time, existente *tarefaBanco) (*tarefaValida, error) {
	v := &tarefaValida{
		Nome:     strings.TrimSpace(e.Nome),
		Tipo:     e.Tipo,
		Registro: e.Registro,
	}
	if v.Nome == "" {
		return nil, erroValidacao("Informe o nome da tarefa.")
	}
	if v.Tipo != metas.TipoDiaria && v.Tipo != metas.TipoDiasFixos && v.Tipo != metas.TipoUnica {
		return nil, erroValidacao("Escolha o tipo da tarefa.")
	}
	if v.Registro != metas.RegistroFiz && v.Registro != metas.RegistroQuantidade {
		return nil, erroValidacao("Escolha a forma de registro.")
	}
	if v.Registro == metas.RegistroQuantidade {
		v.Unidade = strings.TrimSpace(e.Unidade)
	}

	if v.Tipo == metas.TipoDiasFixos {
		vistos := map[int]bool{}
		for _, d := range e.Dias {
			if d < 0 || d > 6 {
				return nil, erroValidacao("Dia da semana inválido.")
			}
			if !vistos[d] {
				vistos[d] = true
				v.Dias = append(v.Dias, d)
			}
		}
		if len(v.Dias) == 0 {
			return nil, erroValidacao("Escolha ao menos um dia da semana.")
		}
		sort.Ints(v.Dias)
	}

	if v.Tipo == metas.TipoUnica {
		prazo, err := lerDataOpcional(e.Prazo, "Prazo inválido.")
		if err != nil {
			return nil, err
		}
		alterado := existente == nil || !mesmaData(existente.Prazo, prazo)
		if prazo != nil && alterado && prazo.Before(hoje) {
			return nil, erroValidacao("O prazo precisa ser hoje ou depois.")
		}
		v.Prazo = prazo
	}

	if e.Meta == nil {
		return v, nil
	}
	m := &metas.Meta{Tipo: e.Meta.Tipo, Valor: e.Meta.Valor}
	if !numeroValido(m.Valor) || !numeroValido(e.Meta.ValorInicial) {
		return nil, erroValidacao("Valor inválido.")
	}
	if m.Valor <= 0 {
		return nil, erroValidacao("A meta precisa ser maior que zero.")
	}

	if v.Tipo == metas.TipoUnica {
		if v.Registro != metas.RegistroQuantidade || v.Prazo == nil {
			return nil, erroValidacao("Só tarefas únicas por quantidade e com prazo podem ter meta.")
		}
		if m.Tipo != metas.MetaLonga {
			return nil, erroValidacao("Tarefas únicas só podem ter meta longa.")
		}
	}

	switch m.Tipo {
	case metas.MetaMensal:
	case metas.MetaLonga:
		m.ValorInicial = e.Meta.ValorInicial
		inicial, err := lerDataOpcional(e.Meta.DataInicial, "Data inicial inválida.")
		if err != nil {
			return nil, err
		}
		if inicial == nil {
			inicial = &hoje
		}
		m.DataInicial = inicial
		if v.Tipo == metas.TipoUnica {
			final := *v.Prazo
			m.DataFinal = &final
		} else {
			final, err := lerDataOpcional(e.Meta.DataFinal, "Data final inválida.")
			if err != nil {
				return nil, err
			}
			if final == nil {
				return nil, erroValidacao("Informe a data final da meta.")
			}
			m.DataFinal = final
		}
		if m.DataFinal.Before(*m.DataInicial) {
			return nil, erroValidacao("A data final precisa ser igual ou posterior à data inicial.")
		}
	default:
		return nil, erroValidacao("Tipo de meta inválido.")
	}
	v.Meta = m
	return v, nil
}
