import { useState } from 'react'

export type Tela = 'hoje' | 'progresso' | 'calendario'

export function useApp() {
  const [tela, setTela] = useState<Tela>('hoje')
  return { tela, setTela }
}
