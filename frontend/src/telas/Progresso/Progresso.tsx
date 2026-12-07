import BarraProgresso from '../../componentes/BarraProgresso/BarraProgresso'
import { useProgresso } from './useProgresso'
import './Progresso.css'

export default function Progresso() {
  const { linhas, erro } = useProgresso()

  return (
    <section className="progresso">
      <h1 className="titulo progresso-titulo">Progresso</h1>
      {erro && <p className="erro">{erro}</p>}
      {linhas && linhas.length === 0 && <p className="vazio">Nenhuma meta</p>}
      {linhas && linhas.length > 0 && (
        <ul className="progresso-lista">
          {linhas.map((linha) => (
            <li key={linha.id} className="progresso-item">
              <div className="progresso-cabecalho">
                <span className="progresso-nome">{linha.nome}</span>
                <span className="progresso-percentual">{linha.percentualTexto}</span>
              </div>
              <BarraProgresso percentual={linha.percentual} />
              <span className="progresso-ritmo">{linha.ritmo}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
