package metas

import "time"

const (
	TipoDiaria    = "diaria"
	TipoDiasFixos = "dias_fixos"
	TipoUnica     = "unica"

	RegistroFiz        = "fiz"
	RegistroQuantidade = "quantidade"

	MetaMensal = "mensal"
	MetaLonga  = "longa"
)

type VersaoDias struct {
	Dias         []int
	VigenteDesde time.Time
}

type Tarefa struct {
	Tipo        string
	Registro    string
	CriadaEm    time.Time
	Prazo       *time.Time
	ConcluidaEm *time.Time
	Versoes     []VersaoDias
}

type Meta struct {
	Tipo         string
	Valor        float64
	ValorInicial float64
	DataInicial  *time.Time
	DataFinal    *time.Time
	VigenteDesde time.Time
	VigenteAte   *time.Time
}

type Registros map[string]float64
