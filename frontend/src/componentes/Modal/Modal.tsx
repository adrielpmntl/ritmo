import type { ReactNode } from 'react'
import './Modal.css'

interface Props {
  titulo: string
  onFechar: () => void
  children: ReactNode
}

export default function Modal({ titulo, onFechar, children }: Props) {
  return (
    <div className="modal-fundo" onMouseDown={onFechar}>
      <div className="modal" onMouseDown={(evento) => evento.stopPropagation()}>
        <div className="modal-cabecalho">
          <h2 className="modal-titulo">{titulo}</h2>
          <button className="modal-fechar" onClick={onFechar} aria-label="Fechar">
            ×
          </button>
        </div>
        <div className="modal-corpo">{children}</div>
      </div>
    </div>
  )
}
