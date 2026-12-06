import { useCallback, useEffect, useState } from 'react'
import type { KeyboardEvent } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { apagarLancamento, listarLancamentos, registrar } from '../../api/tarefas'
import type { Lancamento } from '../../api/tipos'
import { lerNumero } from '../../formatacao/numeros'

export function useListaLancamentos(tarefaId: number, dia: string, onAlterado: () => void) {
  const [lancamentos, setLancamentos] = useState<Lancamento[] | null>(null)
  const [texto, setTexto] = useState('')
  const [erro, setErro] = useState('')

  const carregar = useCallback(async () => {
    try {
      setLancamentos(await listarLancamentos(tarefaId, dia))
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }, [tarefaId, dia])

  useEffect(() => {
    carregar()
  }, [carregar])

  async function adicionar() {
    const valor = lerNumero(texto)
    if (valor === null || valor === 0) {
      setErro('Informe um valor.')
      return
    }
    try {
      await registrar(tarefaId, dia, valor)
      setTexto('')
      setErro('')
      await carregar()
      onAlterado()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  async function apagar(id: number) {
    try {
      await apagarLancamento(id)
      setErro('')
      await carregar()
      onAlterado()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  function aoTeclar(evento: KeyboardEvent<HTMLInputElement>) {
    if (evento.key === 'Enter') adicionar()
  }

  return { lancamentos, texto, setTexto, erro, adicionar, apagar, aoTeclar }
}
