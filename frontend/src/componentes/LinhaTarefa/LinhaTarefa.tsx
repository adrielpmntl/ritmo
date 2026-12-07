import type { ItemHoje } from '../../api/tipos'
import { diaMes } from '../../formatacao/datas'
import { formatarQuantidade } from '../../formatacao/numeros'
import { useLinhaTarefa } from './useLinhaTarefa'
import './LinhaTarefa.css'

interface Props {
  item: ItemHoje
  onAlternar: (item: ItemHoje) => void
  onRegistrar: (item: ItemHoje, valor: number) => Promise<boolean>
  onConcluir: (item: ItemHoje) => void
  onDesfazer: (item: ItemHoje) => void
  onAbrirLancamentos: (item: ItemHoje) => void
}

export default function LinhaTarefa({ item, onAlternar, onRegistrar, onConcluir, onDesfazer, onAbrirLancamentos }: Props) {
  const { texto, invalido, aoTeclar, aoDigitar } = useLinhaTarefa((valor) => onRegistrar(item, valor))
  const feita = item.feitoHoje || item.concluida

  return (
    <li className={feita ? 'linha feita' : 'linha'}>
      {item.registro === 'fiz' ? (
        <button
          className="linha-marca"
          onClick={() => onAlternar(item)}
          aria-label={item.feitoHoje ? 'Desmarcar' : 'Marcar como feita'}
        >
          <span className="linha-marca-check" />
        </button>
      ) : (
        <span className="linha-marca-vazia" />
      )}
      <div className="linha-info">
        <span className="linha-nome">{item.nome}</span>
        {item.prazo && <span className="linha-prazo">Prazo {diaMes(item.prazo)}</span>}
      </div>
      {item.registro === 'quantidade' && (
        <div className="linha-quantidade">
          <button
            className="linha-total"
            onClick={() => onAbrirLancamentos(item)}
            disabled={!item.temLancamentosHoje || item.concluida}
          >
            {formatarQuantidade(item.totalHoje, item.unidade)}
          </button>
          {!item.concluida && (
            <input
              className={invalido ? 'campo linha-campo invalido' : 'campo linha-campo'}
              inputMode="decimal"
              placeholder="+ valor"
              value={texto}
              onChange={(evento) => aoDigitar(evento.target.value)}
              onKeyDown={aoTeclar}
            />
          )}
          {item.tipo === 'unica' && (
            <button
              className={item.concluida ? 'botao botao-pequeno' : 'botao botao-pequeno botao-principal'}
              onClick={() => (item.concluida ? onDesfazer(item) : onConcluir(item))}
            >
              {item.concluida ? 'Desfazer' : 'Concluir'}
            </button>
          )}
        </div>
      )}
    </li>
  )
}
