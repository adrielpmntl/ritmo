import LinhaTarefa from '../../componentes/LinhaTarefa/LinhaTarefa'
import ListaLancamentos from '../../componentes/ListaLancamentos/ListaLancamentos'
import ModalAtrasadas from '../../componentes/ModalAtrasadas/ModalAtrasadas'
import ModalTarefa from '../../componentes/ModalTarefa/ModalTarefa'
import ModalTodasTarefas from '../../componentes/ModalTodasTarefas/ModalTodasTarefas'
import type { ItemHoje } from '../../api/tipos'
import { useHoje } from './useHoje'
import './Hoje.css'

export default function Hoje() {
  const h = useHoje()

  function linha(item: ItemHoje) {
    return (
      <LinhaTarefa
        key={item.id}
        item={item}
        onAlternar={h.alternar}
        onRegistrar={h.registrarValor}
        onConcluir={h.concluir}
        onDesfazer={h.desfazer}
        onAbrirLancamentos={h.abrirLancamentos}
      />
    )
  }

  return (
    <section className="hoje">
      <div className="hoje-topo">
        <h1 className="titulo">Hoje</h1>
        <div className="hoje-acoes">
          {h.dados && h.dados.atrasadas > 0 && (
            <button className="botao" onClick={h.abrirAtrasadas}>
              Atrasadas ({h.dados.atrasadas})
            </button>
          )}
          <button className="botao" onClick={h.abrirTodas}>
            Todas as tarefas
          </button>
          <button className="botao botao-principal" onClick={h.abrirCriacao}>
            Nova tarefa
          </button>
        </div>
      </div>

      {h.erro && <p className="erro hoje-erro">{h.erro}</p>}

      {h.dados && h.dados.tarefas.length === 0 && <p className="vazio">Nenhuma tarefa para hoje</p>}
      {h.dados && h.dados.tarefas.length > 0 && <ul className="hoje-lista">{h.dados.tarefas.map(linha)}</ul>}

      {h.dados && h.dados.outras.length > 0 && (
        <div className="hoje-outras">
          <button className="hoje-outras-botao" onClick={h.alternarOutras}>
            <span>Outras tarefas</span>
            <span className={h.outrasAbertas ? 'hoje-seta aberta' : 'hoje-seta'}>›</span>
          </button>
          {h.outrasAbertas && <ul className="hoje-lista">{h.dados.outras.map(linha)}</ul>}
        </div>
      )}

      {h.criando && <ModalTarefa onFechar={h.fecharCriacao} onSalvo={h.aoCriar} />}
      {h.vendoTodas && <ModalTodasTarefas onFechar={h.fecharTodas} onAlterado={h.carregar} />}
      {h.vendoAtrasadas && <ModalAtrasadas onFechar={h.fecharAtrasadas} onAlterado={h.carregar} />}
      {h.lancamentosDe && (
        <ListaLancamentos
          titulo={h.lancamentosDe.nome}
          tarefaId={h.lancamentosDe.id}
          dia={h.hoje}
          unidade={h.lancamentosDe.unidade}
          permitirAdicionar={false}
          onFechar={h.fecharLancamentos}
          onAlterado={h.carregar}
        />
      )}
    </section>
  )
}
