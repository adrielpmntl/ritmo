import Modal from '../Modal/Modal'
import Confirmacao from '../Confirmacao/Confirmacao'
import { diaMes } from '../../formatacao/datas'
import { useModalAtrasadas } from './useModalAtrasadas'
import './ModalAtrasadas.css'

interface Props {
  onFechar: () => void
  onAlterado: () => void
}

export default function ModalAtrasadas({ onFechar, onAlterado }: Props) {
  const {
    lista,
    erro,
    mudandoId,
    novoPrazo,
    excluindoId,
    hoje,
    setNovoPrazo,
    concluir,
    iniciarMudanca,
    cancelarMudanca,
    salvarPrazo,
    pedirExclusao,
    confirmarExclusao,
    cancelarExclusao,
  } = useModalAtrasadas(onAlterado)

  return (
    <Modal titulo="Atrasadas" onFechar={onFechar}>
      {erro && <p className="erro atrasadas-erro">{erro}</p>}
      {lista && lista.length === 0 && <p className="vazio atrasadas-vazio">Nenhuma tarefa atrasada</p>}
      {lista && lista.length > 0 && (
        <ul className="atrasadas-lista">
          {lista.map((tarefa) => (
            <li key={tarefa.id} className="atrasadas-item">
              <div className="atrasadas-info">
                <span className="atrasadas-nome">{tarefa.nome}</span>
                <span className="atrasadas-prazo">Prazo {diaMes(tarefa.prazo)}</span>
              </div>
              {mudandoId === tarefa.id ? (
                <div className="atrasadas-acoes">
                  <input
                    className="campo atrasadas-data"
                    type="date"
                    min={hoje}
                    value={novoPrazo}
                    onChange={(evento) => setNovoPrazo(evento.target.value)}
                  />
                  <button className="botao botao-pequeno" onClick={cancelarMudanca}>
                    Cancelar
                  </button>
                  <button className="botao botao-pequeno botao-principal" onClick={salvarPrazo}>
                    Salvar
                  </button>
                </div>
              ) : (
                <div className="atrasadas-acoes">
                  <button className="botao botao-pequeno botao-principal" onClick={() => concluir(tarefa.id)}>
                    Concluir
                  </button>
                  <button className="botao botao-pequeno" onClick={() => iniciarMudanca(tarefa.id)}>
                    Mudar prazo
                  </button>
                  <button className="botao botao-pequeno" onClick={() => pedirExclusao(tarefa.id)}>
                    Excluir
                  </button>
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
      {excluindoId !== null && (
        <Confirmacao
          mensagem="Excluir esta tarefa?"
          rotuloConfirmar="Excluir"
          onConfirmar={confirmarExclusao}
          onCancelar={cancelarExclusao}
        />
      )}
    </Modal>
  )
}
