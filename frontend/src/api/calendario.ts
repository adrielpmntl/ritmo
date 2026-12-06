import { requisitar } from './cliente'
import type { Calendario } from './tipos'

export const buscarCalendario = (id: number, mes: string) =>
  requisitar<Calendario>('GET', `/api/calendario/${id}?mes=${mes}`)
