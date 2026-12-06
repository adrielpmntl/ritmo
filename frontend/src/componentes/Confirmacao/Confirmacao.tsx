import './Confirmacao.css'

interface Props {
  mensagem: string
  rotuloConfirmar: string
  onConfirmar: () => void
  onCancelar: () => void
}

export default function Confirmacao({ mensagem, rotuloConfirmar, onConfirmar, onCancelar }: Props) {
  return (
    <div className="confirmacao-fundo" onMouseDown={onCancelar}>
      <div className="confirmacao" onMouseDown={(evento) => evento.stopPropagation()}>
        <p className="confirmacao-mensagem">{mensagem}</p>
        <div className="confirmacao-botoes">
          <button className="botao" onClick={onCancelar}>
            Cancelar
          </button>
          <button className="botao botao-principal" onClick={onConfirmar}>
            {rotuloConfirmar}
          </button>
        </div>
      </div>
    </div>
  )
}
