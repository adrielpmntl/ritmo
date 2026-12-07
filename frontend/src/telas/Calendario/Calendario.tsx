import ListaLancamentos from '../../componentes/ListaLancamentos/ListaLancamentos'
import { diaMes, numeroDoDia } from '../../formatacao/datas'
import { formatarNumero } from '../../formatacao/numeros'
import { useCalendario } from './useCalendario'
import './Calendario.css'

const semana = ['D', 'S', 'T', 'Q', 'Q', 'S', 'S']

export default function Calendario() {
  const c = useCalendario()

  return (
    <section className="calendario">
      <h1 className="titulo calendario-titulo">Calendário</h1>
      {c.erro && <p className="erro calendario-erro">{c.erro}</p>}
      {c.tarefas && c.tarefas.length === 0 && <p className="vazio">Nenhuma tarefa</p>}
      {c.tarefas && c.tarefas.length > 0 && (
        <>
          <select
            className="campo calendario-seletor"
            value={c.selecionadaId ?? ''}
            onChange={(evento) => c.selecionar(evento.target.value)}
          >
            {c.tarefas.map((tarefa) => (
              <option key={tarefa.id} value={tarefa.id}>
                {tarefa.nome}
              </option>
            ))}
          </select>

          <div className="calendario-cabecalho">
            <button className="calendario-seta" onClick={c.mesAnterior} aria-label="Mês anterior">
              ‹
            </button>
            <span className="calendario-mes">{c.nomeMes}</span>
            <button className="calendario-seta" onClick={c.proximoMes} aria-label="Próximo mês">
              ›
            </button>
          </div>

          <div className="calendario-info">
            {c.percentual && <span className="calendario-percentual">{c.percentual}</span>}
            {c.calendario?.bloqueado && <span className="calendario-bloqueado">Edição bloqueada</span>}
          </div>

          {c.calendario && (
            <div className="calendario-grade">
              {semana.map((letra, indice) => (
                <span key={`s${indice}`} className="calendario-semana">
                  {letra}
                </span>
              ))}
              {c.vazios.map((indice) => (
                <span key={`v${indice}`} />
              ))}
              {c.calendario.dias.map((dia) => (
                <button
                  key={dia.data}
                  className={dia.clicavel ? 'calendario-dia clicavel' : 'calendario-dia'}
                  onClick={() => c.clicarDia(dia)}
                  disabled={!dia.clicavel}
                >
                  <span className="calendario-numero">{numeroDoDia(dia.data)}</span>
                  <span className={`calendario-circulo ${dia.estado}`}>
                    {dia.valor !== null && formatarNumero(dia.valor)}
                  </span>
                </button>
              ))}
            </div>
          )}
        </>
      )}

      {c.diaAberto && c.calendario && (
        <ListaLancamentos
          titulo={`${c.calendario.tarefa.nome} · ${diaMes(c.diaAberto.data)}`}
          tarefaId={c.calendario.tarefa.id}
          dia={c.diaAberto.data}
          unidade={c.calendario.tarefa.unidade}
          permitirAdicionar
          onFechar={c.fecharDia}
          onAlterado={c.carregar}
        />
      )}
    </section>
  )
}
