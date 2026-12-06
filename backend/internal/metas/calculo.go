package metas

import (
	"math"
	"time"
)

const (
	RitmoAndamento = "andamento"
	RitmoAtingida  = "atingida"
	RitmoSemDias   = "sem_dias"
	RitmoEncerrada = "encerrada"
	RitmoFutura    = "futura"

	DiaVerde    = "verde"
	DiaCinza    = "cinza"
	DiaContorno = "contorno"
	DiaNeutro   = "neutro"
)

type Ritmo struct {
	Estado string
	Faltam float64
	Dias   int
	Inicio *time.Time
}

type Progresso struct {
	Atual      float64
	Alvo       float64
	Percentual float64
	Encerrada  bool
	Ritmo      Ritmo
}

func arredondar(valor float64) float64 {
	return math.Round(valor*1e6) / 1e6
}

func Periodo(m Meta, referencia time.Time) (time.Time, time.Time) {
	if m.Tipo == MetaLonga && m.DataInicial != nil && m.DataFinal != nil {
		return *m.DataInicial, *m.DataFinal
	}
	return InicioDoMes(referencia), FimDoMes(referencia)
}

func SomaPeriodo(registros Registros, inicio, fim time.Time) float64 {
	de, ate := FormatarData(inicio), FormatarData(fim)
	soma := 0.0
	for dia, valor := range registros {
		if dia >= de && dia <= ate {
			soma += valor
		}
	}
	return arredondar(soma)
}

func DiasRestantes(t Tarefa, registros Registros, hoje, fim time.Time) int {
	inicio := hoje
	if _, registrado := registros[FormatarData(hoje)]; registrado {
		inicio = ProximoDia(hoje)
	}
	diasAtuais := DiasEm(t.Versoes, hoje)
	total := 0
	for dia := inicio; !dia.After(fim); dia = ProximoDia(dia) {
		if t.Tipo == TipoDiasFixos && !contem(diasAtuais, int(dia.Weekday())) {
			continue
		}
		total++
	}
	return total
}

func Encerrada(t Tarefa, m Meta, hoje time.Time) bool {
	if m.Tipo != MetaLonga {
		return false
	}
	_, fim := Periodo(m, hoje)
	return hoje.After(fim) || (t.Tipo == TipoUnica && t.ConcluidaEm != nil)
}

func Calcular(t Tarefa, m Meta, registros Registros, hoje time.Time) Progresso {
	inicio, fim := Periodo(m, hoje)
	atual := SomaPeriodo(registros, inicio, fim)
	if m.Tipo == MetaLonga {
		atual = arredondar(atual + m.ValorInicial)
	}
	p := Progresso{Atual: atual, Alvo: m.Valor, Encerrada: Encerrada(t, m, hoje)}
	if m.Valor > 0 {
		p.Percentual = arredondar(atual / m.Valor * 100)
	}
	faltam := arredondar(m.Valor - atual)

	switch {
	case m.Tipo == MetaLonga && !p.Encerrada && hoje.Before(inicio):
		p.Ritmo = Ritmo{Estado: RitmoFutura, Inicio: &inicio}
	case atual >= m.Valor:
		p.Ritmo = Ritmo{Estado: RitmoAtingida}
	case p.Encerrada:
		p.Ritmo = Ritmo{Estado: RitmoEncerrada, Faltam: faltam}
	default:
		dias := DiasRestantes(t, registros, hoje, fim)
		if dias == 0 {
			p.Ritmo = Ritmo{Estado: RitmoSemDias, Faltam: faltam}
		} else {
			p.Ritmo = Ritmo{Estado: RitmoAndamento, Faltam: faltam, Dias: dias}
		}
	}
	return p
}

func MetaDoMes(lista []Meta, mes time.Time) *Meta {
	inicio, fim := InicioDoMes(mes), FimDoMes(mes)
	for i := range lista {
		m := lista[i]
		if !m.VigenteDesde.After(fim) && (m.VigenteAte == nil || !m.VigenteAte.Before(inicio)) {
			return &lista[i]
		}
	}
	return nil
}

func PercentualDoMes(t Tarefa, m Meta, registros Registros, mes, hoje time.Time) float64 {
	if m.Tipo == MetaMensal {
		if m.Valor <= 0 {
			return 0
		}
		return arredondar(SomaPeriodo(registros, InicioDoMes(mes), FimDoMes(mes)) / m.Valor * 100)
	}
	return Calcular(t, m, registros, hoje).Percentual
}

func EstadoDia(t Tarefa, metaDoMes *Meta, registros Registros, dia, hoje time.Time) string {
	if valor, registrado := registros[FormatarData(dia)]; registrado && valor > 0 {
		return DiaVerde
	}
	if metaDoMes != nil && metaDoMes.Tipo == MetaLonga {
		inicio, fim := Periodo(*metaDoMes, dia)
		if dia.Before(inicio) || dia.After(fim) {
			return DiaNeutro
		}
	}
	if !dia.Before(hoje) {
		if t.Tipo == TipoDiasFixos && DiaFixo(t.Versoes, dia) {
			return DiaContorno
		}
		return DiaNeutro
	}
	if dia.Before(t.CriadaEm) {
		return DiaNeutro
	}
	switch t.Tipo {
	case TipoDiaria:
		return DiaCinza
	case TipoDiasFixos:
		if DiaFixo(t.Versoes, dia) {
			return DiaCinza
		}
	}
	return DiaNeutro
}
