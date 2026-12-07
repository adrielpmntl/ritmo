import { useEffect, useState } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { buscarProgresso } from '../../api/progresso'
import type { ItemProgresso } from '../../api/tipos'
import { formatarNumero } from '../../formatacao/numeros'
import { textoRitmo } from '../../formatacao/ritmo'

export interface LinhaProgresso {
  id: number
  nome: string
  percentual: number
  percentualTexto: string
  ritmo: string
}

function paraLinha(item: ItemProgresso): LinhaProgresso {
  return {
    id: item.tarefaId,
    nome: item.nome,
    percentual: item.percentual,
    percentualTexto: `${formatarNumero(Math.round(item.percentual))}%`,
    ritmo: textoRitmo(item),
  }
}

export function useProgresso() {
  const [linhas, setLinhas] = useState<LinhaProgresso[] | null>(null)
  const [erro, setErro] = useState('')

  useEffect(() => {
    buscarProgresso()
      .then((itens) => setLinhas(itens.map(paraLinha)))
      .catch((e) => setErro(mensagemDeErro(e)))
  }, [])

  return { linhas, erro }
}
