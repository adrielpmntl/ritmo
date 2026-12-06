import BarraTopo from './componentes/BarraTopo/BarraTopo'
import Calendario from './telas/Calendario/Calendario'
import Hoje from './telas/Hoje/Hoje'
import Progresso from './telas/Progresso/Progresso'
import { useApp } from './useApp'
import './App.css'

export default function App() {
  const { tela, setTela } = useApp()

  return (
    <div className="app">
      <BarraTopo tela={tela} onMudar={setTela} />
      <main className="app-conteudo">
        {tela === 'hoje' && <Hoje />}
        {tela === 'progresso' && <Progresso />}
        {tela === 'calendario' && <Calendario />}
      </main>
    </div>
  )
}
