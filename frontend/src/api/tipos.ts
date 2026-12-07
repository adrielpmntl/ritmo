export type TipoTarefa = 'diaria' | 'dias_fixos' | 'unica'
export type FormaRegistro = 'fiz' | 'quantidade'
export type TipoMeta = 'mensal' | 'longa'

export interface Meta {
  tipo: TipoMeta
  valor: number
  valorInicial: number
  dataInicial: string | null
  dataFinal: string | null
}

export interface Tarefa {
  id: number
  nome: string
  tipo: TipoTarefa
  registro: FormaRegistro
  unidade: string
  prazo: string | null
  concluidaEm: string | null
  criadaEm: string
  dias: number[]
  meta: Meta | null
  atrasada: boolean
}

export interface EntradaTarefa {
  nome: string
  tipo?: TipoTarefa
  registro?: FormaRegistro
  unidade: string
  dias: number[]
  prazo: string | null
  meta: Meta | null
}

export interface ItemHoje {
  id: number
  nome: string
  tipo: TipoTarefa
  registro: FormaRegistro
  unidade: string
  prazo: string | null
  concluida: boolean
  feitoHoje: boolean
  totalHoje: number
  temLancamentosHoje: boolean
}

export interface Hoje {
  tarefas: ItemHoje[]
  outras: ItemHoje[]
  atrasadas: number
}

export interface Atrasada {
  id: number
  nome: string
  prazo: string
}

export interface Lancamento {
  id: number
  valor: number
}

export type EstadoRitmo = 'andamento' | 'atingida' | 'sem_dias' | 'encerrada' | 'futura'

export interface Ritmo {
  estado: EstadoRitmo
  faltam: number
  dias: number
  inicio: string | null
}

export interface ItemProgresso {
  tarefaId: number
  nome: string
  registro: FormaRegistro
  unidade: string
  metaTipo: TipoMeta
  percentual: number
  ritmo: Ritmo
}

export type EstadoDia = 'verde' | 'cinza' | 'contorno' | 'neutro'

export interface DiaCalendario {
  data: string
  estado: EstadoDia
  marcado: boolean
  valor: number | null
  clicavel: boolean
}

export interface Calendario {
  tarefa: {
    id: number
    nome: string
    tipo: TipoTarefa
    registro: FormaRegistro
    unidade: string
  }
  mes: string
  dias: DiaCalendario[]
  meta: { tipo: TipoMeta; percentual: number } | null
  bloqueado: boolean
}
