import { larguraDaBarra } from './barraProgresso'
import './BarraProgresso.css'

interface Props {
  percentual: number
}

export default function BarraProgresso({ percentual }: Props) {
  return (
    <div className="barra-progresso">
      <div className="barra-progresso-preenchida" style={{ width: larguraDaBarra(percentual) }} />
    </div>
  )
}
