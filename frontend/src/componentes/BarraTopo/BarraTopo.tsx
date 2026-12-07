import type { Tela } from '../../useApp'
import './BarraTopo.css'

interface Props {
  tela: Tela
  onMudar: (tela: Tela) => void
}

const abas: { tela: Tela; rotulo: string }[] = [
  { tela: 'hoje', rotulo: 'Hoje' },
  { tela: 'progresso', rotulo: 'Progresso' },
  { tela: 'calendario', rotulo: 'Calendário' },
]

export default function BarraTopo({ tela, onMudar }: Props) {
  return (
    <header className="barra-topo">
      <div className="barra-topo-interna">
        <span className="barra-topo-marca">Ritmo</span>
        <nav className="barra-topo-abas">
          {abas.map((aba) => (
            <button
              key={aba.tela}
              className={aba.tela === tela ? 'barra-topo-aba ativa' : 'barra-topo-aba'}
              onClick={() => onMudar(aba.tela)}
            >
              {aba.rotulo}
            </button>
          ))}
        </nav>
      </div>
    </header>
  )
}
