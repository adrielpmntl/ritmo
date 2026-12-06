import Modal from '../Modal/Modal'
import { formatarQuantidade } from '../../formatacao/numeros'
import { useListaLancamentos } from './useListaLancamentos'
import './ListaLancamentos.css'

interface Props {
  titulo: string
  tarefaId: number
  dia: string
  unidade: string
  permitirAdicionar: boolean
  onFechar: () => void
  onAlterado: () => void
}

export default function ListaLancamentos({ titulo, tarefaId, dia, unidade, permitirAdicionar, onFechar, onAlterado }: Props) {
  const { lancamentos, texto, setTexto, erro, adicionar, apagar, aoTeclar } = useListaLancamentos(tarefaId, dia, onAlterado)

  return (
    <Modal titulo={titulo} onFechar={onFechar}>
      {permitirAdicionar && (
        <div className="lancamentos-adicionar">
          <input
            className="campo"
            inputMode="decimal"
            placeholder="Valor"
            value={texto}
            onChange={(evento) => setTexto(evento.target.value)}
            onKeyDown={aoTeclar}
            autoFocus
          />
          <button className="botao botao-principal" onClick={adicionar}>
            Adicionar
          </button>
        </div>
      )}
      {erro && <p className="erro lancamentos-erro">{erro}</p>}
      {lancamentos && lancamentos.length === 0 && <p className="vazio lancamentos-vazio">Nenhum lançamento</p>}
      {lancamentos && lancamentos.length > 0 && (
        <ul className="lancamentos-lista">
          {lancamentos.map((lancamento) => (
            <li key={lancamento.id} className="lancamentos-item">
              <span>{formatarQuantidade(lancamento.valor, unidade)}</span>
              <button className="botao botao-pequeno" onClick={() => apagar(lancamento.id)}>
                Apagar
              </button>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}
