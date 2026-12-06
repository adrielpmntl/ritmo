package metas

import "time"

const formatoData = "2006-01-02"

func NovaData(ano int, mes time.Month, dia int) time.Time {
	return time.Date(ano, mes, dia, 0, 0, 0, 0, time.UTC)
}

func LerData(texto string) (time.Time, error) {
	return time.ParseInLocation(formatoData, texto, time.UTC)
}

func FormatarData(data time.Time) string {
	return data.Format(formatoData)
}

func InicioDoMes(data time.Time) time.Time {
	return NovaData(data.Year(), data.Month(), 1)
}

func FimDoMes(data time.Time) time.Time {
	return InicioDoMes(data).AddDate(0, 1, -1)
}

func ProximoDia(data time.Time) time.Time {
	return data.AddDate(0, 0, 1)
}

func DiasEm(versoes []VersaoDias, data time.Time) []int {
	var dias []int
	for _, v := range versoes {
		if !v.VigenteDesde.After(data) {
			dias = v.Dias
		}
	}
	return dias
}

func contem(dias []int, dia int) bool {
	for _, d := range dias {
		if d == dia {
			return true
		}
	}
	return false
}

func DiaFixo(versoes []VersaoDias, data time.Time) bool {
	return contem(DiasEm(versoes, data), int(data.Weekday()))
}

func Agendada(t Tarefa, data time.Time) bool {
	switch t.Tipo {
	case TipoDiaria:
		return true
	case TipoDiasFixos:
		return DiaFixo(t.Versoes, data)
	}
	return false
}
