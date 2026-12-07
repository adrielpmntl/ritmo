package metas

import (
	"testing"
	"time"
)

func d(texto string) time.Time {
	data, err := LerData(texto)
	if err != nil {
		panic(err)
	}
	return data
}

func p(texto string) *time.Time {
	data := d(texto)
	return &data
}

func diaria(registro string) Tarefa {
	return Tarefa{Tipo: TipoDiaria, Registro: registro, CriadaEm: d("2026-11-01")}
}

func diasFixos(dias ...int) Tarefa {
	return Tarefa{
		Tipo:     TipoDiasFixos,
		Registro: RegistroFiz,
		CriadaEm: d("2026-11-01"),
		Versoes:  []VersaoDias{{Dias: dias, VigenteDesde: d("2026-11-01")}},
	}
}

func mensal(valor float64) Meta {
	return Meta{Tipo: MetaMensal, Valor: valor, VigenteDesde: d("2026-11-01")}
}

func longa(valor, inicial float64, inicio, fim string) Meta {
	return Meta{Tipo: MetaLonga, Valor: valor, ValorInicial: inicial, DataInicial: p(inicio), DataFinal: p(fim), VigenteDesde: d("2026-11-01")}
}

func TestMensalContaVezesDoMes(t *testing.T) {
	regs := Registros{"2026-11-30": 1, "2026-12-01": 1, "2026-12-02": 1, "2026-12-03": 1}
	r := Calcular(diaria(RegistroFiz), mensal(20), regs, d("2026-12-03"))
	if r.Atual != 3 || r.Percentual != 15 {
		t.Fatalf("atual %v, percentual %v", r.Atual, r.Percentual)
	}
}

func TestMensalSomaQuantidadeComNegativos(t *testing.T) {
	regs := Registros{"2026-12-01": 100, "2026-12-02": -30.5, "2026-12-03": 10.25}
	r := Calcular(diaria(RegistroQuantidade), mensal(200), regs, d("2026-12-03"))
	if r.Atual != 79.75 {
		t.Fatalf("atual %v", r.Atual)
	}
}

func TestPercentualPassaDeCem(t *testing.T) {
	regs := Registros{}
	for dia := d("2026-12-01"); !dia.After(d("2026-12-11")); dia = ProximoDia(dia) {
		regs[FormatarData(dia)] = 1
	}
	r := Calcular(diaria(RegistroFiz), mensal(10), regs, d("2026-12-11"))
	if r.Percentual != 110 || r.Ritmo.Estado != RitmoAtingida {
		t.Fatalf("percentual %v, estado %v", r.Percentual, r.Ritmo.Estado)
	}
}

func TestRitmoDiariaIncluiHojeSemRegistro(t *testing.T) {
	r := Calcular(diaria(RegistroFiz), mensal(20), Registros{}, d("2026-12-20"))
	if r.Ritmo.Estado != RitmoAndamento || r.Ritmo.Faltam != 20 || r.Ritmo.Dias != 12 {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestRitmoNaoIncluiHojeQuandoJaRegistrou(t *testing.T) {
	regs := Registros{"2026-12-20": 1}
	r := Calcular(diaria(RegistroFiz), mensal(20), regs, d("2026-12-20"))
	if r.Ritmo.Faltam != 19 || r.Ritmo.Dias != 11 {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestRitmoNaoIncluiHojeComRegistroDeSomaZero(t *testing.T) {
	regs := Registros{"2026-12-20": 0}
	r := Calcular(diaria(RegistroQuantidade), mensal(20), regs, d("2026-12-20"))
	if r.Ritmo.Dias != 11 {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestRitmoDiasFixosContaSoDiasFixosRestantes(t *testing.T) {
	tarefa := diasFixos(1, 3, 5)
	r := Calcular(tarefa, mensal(12), Registros{}, d("2026-12-21"))
	if r.Ritmo.Dias != 5 {
		t.Fatalf("dias %v", r.Ritmo.Dias)
	}
}

func TestRitmoDiasFixosUsaVersaoAtual(t *testing.T) {
	tarefa := diasFixos(1, 3, 5)
	tarefa.Versoes = append(tarefa.Versoes, VersaoDias{Dias: []int{2}, VigenteDesde: d("2026-12-21")})
	r := Calcular(tarefa, mensal(12), Registros{}, d("2026-12-21"))
	if r.Ritmo.Dias != 2 {
		t.Fatalf("dias %v", r.Ritmo.Dias)
	}
}

func TestRitmoSemDiasRestantes(t *testing.T) {
	tarefa := diasFixos(1)
	regs := Registros{"2026-12-28": 1}
	r := Calcular(tarefa, mensal(8), regs, d("2026-12-28"))
	if r.Ritmo.Estado != RitmoSemDias || r.Ritmo.Faltam != 7 {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestLongaSomaValorInicialEPeriodo(t *testing.T) {
	regs := Registros{"2026-10-31": 999, "2026-11-01": 100, "2026-12-15": 200, "2027-08-01": 999}
	m := longa(3000, 500, "2026-11-01", "2027-07-31")
	r := Calcular(diaria(RegistroQuantidade), m, regs, d("2026-12-15"))
	if r.Atual != 800 {
		t.Fatalf("atual %v", r.Atual)
	}
}

func TestLongaContaDataFinal(t *testing.T) {
	regs := Registros{"2027-07-31": 50}
	m := longa(100, 0, "2027-07-01", "2027-07-31")
	r := Calcular(diaria(RegistroQuantidade), m, regs, d("2027-07-31"))
	if r.Atual != 50 || r.Encerrada {
		t.Fatalf("%+v", r)
	}
	if r.Ritmo.Estado != RitmoSemDias {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestLongaEncerradaSemAtingir(t *testing.T) {
	regs := Registros{"2027-07-10": 2500}
	m := longa(3000, 0, "2027-01-01", "2027-07-31")
	r := Calcular(diaria(RegistroQuantidade), m, regs, d("2027-08-01"))
	if !r.Encerrada || r.Ritmo.Estado != RitmoEncerrada || r.Ritmo.Faltam != 500 {
		t.Fatalf("%+v", r)
	}
}

func TestLongaEncerradaAtingida(t *testing.T) {
	regs := Registros{"2027-07-10": 3100}
	m := longa(3000, 0, "2027-01-01", "2027-07-31")
	r := Calcular(diaria(RegistroQuantidade), m, regs, d("2027-08-01"))
	if !r.Encerrada || r.Ritmo.Estado != RitmoAtingida {
		t.Fatalf("%+v", r)
	}
}

func TestLongaFutura(t *testing.T) {
	m := longa(100, 0, "2027-01-10", "2027-03-31")
	r := Calcular(diaria(RegistroFiz), m, Registros{}, d("2026-12-20"))
	if r.Ritmo.Estado != RitmoFutura || !r.Ritmo.Inicio.Equal(d("2027-01-10")) {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestLongaDiasRestantesAteDataFinal(t *testing.T) {
	m := longa(3000, 0, "2026-12-01", "2026-12-31")
	r := Calcular(diaria(RegistroQuantidade), m, Registros{}, d("2026-12-20"))
	if r.Ritmo.Dias != 12 || r.Ritmo.Faltam != 3000 {
		t.Fatalf("%+v", r.Ritmo)
	}
}

func TestUnicaConcluidaEncerraMeta(t *testing.T) {
	tarefa := Tarefa{Tipo: TipoUnica, Registro: RegistroQuantidade, CriadaEm: d("2026-12-01"), Prazo: p("2027-07-31"), ConcluidaEm: p("2026-12-20")}
	m := longa(3000, 0, "2026-12-01", "2027-07-31")
	r := Calcular(tarefa, m, Registros{"2026-12-10": 1000}, d("2026-12-20"))
	if !r.Encerrada || r.Ritmo.Estado != RitmoEncerrada || r.Ritmo.Faltam != 2000 {
		t.Fatalf("%+v", r)
	}
}

func TestUnicaAtrasadaEncerraMeta(t *testing.T) {
	tarefa := Tarefa{Tipo: TipoUnica, Registro: RegistroQuantidade, CriadaEm: d("2026-12-01"), Prazo: p("2026-12-15")}
	m := longa(100, 0, "2026-12-01", "2026-12-15")
	r := Calcular(tarefa, m, Registros{}, d("2026-12-16"))
	if !r.Encerrada || r.Ritmo.Estado != RitmoEncerrada {
		t.Fatalf("%+v", r)
	}
}

func TestMetaDoMesRespeitaVigencia(t *testing.T) {
	antiga := Meta{Tipo: MetaMensal, Valor: 12, VigenteDesde: d("2026-10-01"), VigenteAte: p("2026-11-30")}
	nova := Meta{Tipo: MetaMensal, Valor: 8, VigenteDesde: d("2026-12-01")}
	lista := []Meta{antiga, nova}
	if m := MetaDoMes(lista, d("2026-11-15")); m == nil || m.Valor != 12 {
		t.Fatalf("novembro %+v", m)
	}
	if m := MetaDoMes(lista, d("2027-03-01")); m == nil || m.Valor != 8 {
		t.Fatalf("março %+v", m)
	}
	if m := MetaDoMes(lista, d("2026-09-01")); m != nil {
		t.Fatalf("setembro %+v", m)
	}
}

func TestPercentualDoMesUsaOMesEscolhido(t *testing.T) {
	regs := Registros{"2026-11-02": 1, "2026-11-03": 1, "2026-12-01": 1}
	if v := PercentualDoMes(diaria(RegistroFiz), mensal(4), regs, d("2026-11-01"), d("2026-12-05")); v != 50 {
		t.Fatalf("percentual %v", v)
	}
}

func TestEstadosDiaria(t *testing.T) {
	tarefa := diaria(RegistroFiz)
	regs := Registros{"2026-12-02": 1, "2026-10-20": 1}
	hoje := d("2026-12-05")
	casos := map[string]string{
		"2026-12-02": DiaVerde,
		"2026-12-03": DiaCinza,
		"2026-10-20": DiaVerde,
		"2026-10-21": DiaNeutro,
		"2026-12-05": DiaNeutro,
		"2026-12-06": DiaNeutro,
	}
	for dia, esperado := range casos {
		if e := EstadoDia(tarefa, nil, regs, d(dia), hoje); e != esperado {
			t.Errorf("%s: %s, esperado %s", dia, e, esperado)
		}
	}
}

func TestEstadosDiasFixos(t *testing.T) {
	tarefa := diasFixos(1, 3, 5)
	tarefa.Versoes = append(tarefa.Versoes, VersaoDias{Dias: []int{2}, VigenteDesde: d("2026-12-07")})
	regs := Registros{"2026-12-02": 1}
	hoje := d("2026-12-08")
	casos := map[string]string{
		"2026-12-02": DiaVerde,
		"2026-12-04": DiaCinza,
		"2026-12-03": DiaNeutro,
		"2026-12-07": DiaNeutro,
		"2026-12-08": DiaContorno,
		"2026-12-15": DiaContorno,
		"2026-12-14": DiaNeutro,
	}
	for dia, esperado := range casos {
		if e := EstadoDia(tarefa, nil, regs, d(dia), hoje); e != esperado {
			t.Errorf("%s: %s, esperado %s", dia, e, esperado)
		}
	}
}

func TestEstadoQuantidadeNaoPositiva(t *testing.T) {
	tarefa := diaria(RegistroQuantidade)
	regs := Registros{"2026-12-02": 0, "2026-12-03": -10, "2026-12-04": 0.5}
	hoje := d("2026-12-05")
	casos := map[string]string{
		"2026-12-02": DiaCinza,
		"2026-12-03": DiaCinza,
		"2026-12-04": DiaVerde,
	}
	for dia, esperado := range casos {
		if e := EstadoDia(tarefa, nil, regs, d(dia), hoje); e != esperado {
			t.Errorf("%s: %s, esperado %s", dia, e, esperado)
		}
	}
}

func TestEstadosForaDoPeriodoDaLonga(t *testing.T) {
	tarefa := diasFixos(1, 3, 5)
	m := longa(10, 0, "2026-12-07", "2026-12-18")
	regs := Registros{"2026-12-02": 1}
	hoje := d("2026-12-10")
	casos := map[string]string{
		"2026-12-02": DiaVerde,
		"2026-12-04": DiaNeutro,
		"2026-12-09": DiaCinza,
		"2026-12-16": DiaContorno,
		"2026-12-21": DiaNeutro,
	}
	for dia, esperado := range casos {
		if e := EstadoDia(tarefa, &m, regs, d(dia), hoje); e != esperado {
			t.Errorf("%s: %s, esperado %s", dia, e, esperado)
		}
	}
}

func TestEstadosUnica(t *testing.T) {
	tarefa := Tarefa{Tipo: TipoUnica, Registro: RegistroQuantidade, CriadaEm: d("2026-12-01"), Prazo: p("2026-12-31")}
	m := longa(100, 0, "2026-12-01", "2026-12-31")
	regs := Registros{"2026-12-02": 20}
	hoje := d("2026-12-10")
	casos := map[string]string{
		"2026-12-02": DiaVerde,
		"2026-12-03": DiaNeutro,
		"2026-12-10": DiaNeutro,
		"2026-12-20": DiaNeutro,
	}
	for dia, esperado := range casos {
		if e := EstadoDia(tarefa, &m, regs, d(dia), hoje); e != esperado {
			t.Errorf("%s: %s, esperado %s", dia, e, esperado)
		}
	}
}
