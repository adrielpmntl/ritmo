import { requisitar } from './cliente'
import type { Atrasada, EntradaTarefa, Hoje, Lancamento, Tarefa } from './tipos'

export const buscarHoje = () => requisitar<Hoje>('GET', '/api/hoje')

export const listarTarefas = () => requisitar<Tarefa[]>('GET', '/api/tarefas')

export const criarTarefa = (entrada: EntradaTarefa) => requisitar<Tarefa>('POST', '/api/tarefas', entrada)

export const editarTarefa = (id: number, entrada: EntradaTarefa) =>
  requisitar<Tarefa>('PUT', `/api/tarefas/${id}`, entrada)

export const excluirTarefa = (id: number) => requisitar<void>('DELETE', `/api/tarefas/${id}`)

export const listarAtrasadas = () => requisitar<Atrasada[]>('GET', '/api/atrasadas')

export const mudarPrazo = (id: number, prazo: string) =>
  requisitar<void>('PUT', `/api/tarefas/${id}/prazo`, { prazo })

export const concluirTarefa = (id: number) => requisitar<void>('POST', `/api/tarefas/${id}/conclusao`)

export const desfazerConclusao = (id: number) => requisitar<void>('DELETE', `/api/tarefas/${id}/conclusao`)

export const listarLancamentos = (id: number, dia: string) =>
  requisitar<Lancamento[]>('GET', `/api/tarefas/${id}/registros?dia=${dia}`)

export const registrar = (id: number, dia: string, valor = 1) =>
  requisitar<void>('POST', `/api/tarefas/${id}/registros`, { dia, valor })

export const desmarcar = (id: number, dia: string) =>
  requisitar<void>('DELETE', `/api/tarefas/${id}/registros?dia=${dia}`)

export const apagarLancamento = (id: number) => requisitar<void>('DELETE', `/api/registros/${id}`)
