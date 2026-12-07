import { useState } from 'react'
import type { KeyboardEvent } from 'react'
import { lerNumero } from '../../formatacao/numeros'

export function useLinhaTarefa(onRegistrar: (valor: number) => Promise<boolean>) {
  const [texto, setTexto] = useState('')
  const [invalido, setInvalido] = useState(false)

  async function aoTeclar(evento: KeyboardEvent<HTMLInputElement>) {
    if (evento.key !== 'Enter') return
    const valor = lerNumero(texto)
    if (valor === null || valor === 0) {
      setInvalido(true)
      return
    }
    if (await onRegistrar(valor)) {
      setTexto('')
      setInvalido(false)
    }
  }

  function aoDigitar(valor: string) {
    setTexto(valor)
    setInvalido(false)
  }

  return { texto, invalido, aoTeclar, aoDigitar }
}
