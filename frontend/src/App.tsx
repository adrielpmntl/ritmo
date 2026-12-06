import BarraTopo from './componentes/BarraTopo/BarraTopo'
import { useApp } from './useApp'
import './App.css'

export default function App() {
  const { tela, setTela } = useApp()

  return (
    <div className="app">
      <BarraTopo tela={tela} onMudar={setTela} />
      <main className="app-conteudo" />
    </div>
  )
}
