package tarefas

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"ritmo/internal/metas"
)

var (
	erroNaoEncontrada = errors.New("Tarefa não encontrada.")
	erroBloqueada     = errors.New("Edição bloqueada.")
)

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if corpo != nil {
		_ = json.NewEncoder(w).Encode(corpo)
	}
}

func falhar(w http.ResponseWriter, err error) {
	var validacao erroValidacao
	switch {
	case errors.As(err, &validacao):
		responder(w, http.StatusBadRequest, map[string]string{"erro": validacao.Error()})
	case errors.Is(err, erroNaoEncontrada):
		responder(w, http.StatusNotFound, map[string]string{"erro": err.Error()})
	case errors.Is(err, erroBloqueada):
		responder(w, http.StatusConflict, map[string]string{"erro": err.Error()})
	default:
		log.Print(err)
		responder(w, http.StatusInternalServerError, map[string]string{"erro": "Algo deu errado."})
	}
}

func hojeDe(r *http.Request) (time.Time, error) {
	hoje, err := metas.LerData(r.URL.Query().Get("data"))
	if err != nil {
		return time.Time{}, erroValidacao("Data de hoje inválida.")
	}
	return hoje, nil
}

func idDe(r *http.Request, nome string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(nome), 10, 64)
	if err != nil || id <= 0 {
		return 0, erroNaoEncontrada
	}
	return id, nil
}

func lerCorpo(r *http.Request, destino any) error {
	if err := json.NewDecoder(r.Body).Decode(destino); err != nil {
		return erroValidacao("Dados inválidos.")
	}
	return nil
}
