import type { ItemProgresso } from '../api/tipos'
import { diaMes } from './datas'
import { formatarValor } from './numeros'

export function textoRitmo(item: ItemProgresso): string {
  const { ritmo } = item
  const faltam = formatarValor(ritmo.faltam, item.registro, item.unidade)
  switch (ritmo.estado) {
    case 'atingida':
      return 'Meta atingida'
    case 'encerrada':
      return `Encerrada: faltaram ${faltam}`
    case 'sem_dias':
      return `Faltam ${faltam}, sem dias restantes`
    case 'futura':
      return `Começa em ${ritmo.inicio ? diaMes(ritmo.inicio) : ''}`
    default:
      return `Faltam ${faltam} em ${ritmo.dias} ${ritmo.dias === 1 ? 'dia' : 'dias'}`
  }
}
