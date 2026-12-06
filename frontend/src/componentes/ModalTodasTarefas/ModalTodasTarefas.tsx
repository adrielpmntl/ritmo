import Modal from '../Modal/Modal'
import Confirmacao from '../Confirmacao/Confirmacao'
import ModalTarefa from '../ModalTarefa/ModalTarefa'
import { useModalTodasTarefas } from './useModalTodasTarefas'
import './ModalTodasTarefas.css'

interface Props {
  onFechar: () => void
  onAlterado: () => void
}

export default function ModalTodasTarefas({ onFechar, onAlterado }: Props) {
  const {
    lista,
    erro,
    editando,
    excluindoId,
    editar,
    fecharEdicao,
    aoSalvar,
    desfazer,
    pedirExclusao,
    confirmarExclusao,
    cancelarExclusao,
  } = useModalTodasTarefas(onAlterado)

  if (editando) {
    return <ModalTarefa tarefa={editando} onFechar={fecharEdicao} onSalvo={aoSalvar} />
  }

  return (
    <Modal titulo="Todas as tarefas" onFechar={onFechar}>
      {erro && <p className="erro todas-erro">{erro}</p>}
      {lista && lista.length === 0 && <p className="vazio todas-vazio">Nenhuma tarefa</p>}
      {lista && lista.length > 0 && (
        <ul className="todas-lista">
          {lista.map((tarefa) => (
            <li key={tarefa.id} className="todas-item">
              <span className={tarefa.concluidaEm ? 'todas-nome concluida' : 'todas-nome'}>{tarefa.nome}</span>
              <div className="todas-acoes">
                {tarefa.concluidaEm && (
                  <button className="botao botao-pequeno" onClick={() => desfazer(tarefa.id)}>
                    Desfazer conclusão
                  </button>
                )}
                <button className="botao botao-pequeno" onClick={() => editar(tarefa)}>
                  Editar
                </button>
                <button className="botao botao-pequeno" onClick={() => pedirExclusao(tarefa.id)}>
                  Excluir
                </button>
              </div>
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
