import { requisitar } from './cliente'
import type { ItemProgresso } from './tipos'

export const buscarProgresso = () => requisitar<ItemProgresso[]>('GET', '/api/progresso')
