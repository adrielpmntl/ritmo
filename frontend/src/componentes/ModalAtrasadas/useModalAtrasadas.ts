import { useCallback, useEffect, useState } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { concluirTarefa, excluirTarefa, listarAtrasadas, mudarPrazo } from '../../api/tarefas'
import type { Atrasada } from '../../api/tipos'
import { hojeISO } from '../../formatacao/datas'

export function useModalAtrasadas(onAlterado: () => void) {
  const [lista, setLista] = useState<Atrasada[] | null>(null)
  const [erro, setErro] = useState('')
  const [mudandoId, setMudandoId] = useState<number | null>(null)
  const [novoPrazo, setNovoPrazo] = useState('')
  const [excluindoId, setExcluindoId] = useState<number | null>(null)

  const carregar = useCallback(async () => {
    try {
      setLista(await listarAtrasadas())
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }, [])

  useEffect(() => {
    carregar()
  }, [carregar])

  async function executar(acao: () => Promise<void>) {
    try {
      await acao()
      setErro('')
      await carregar()
      onAlterado()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  function concluir(id: number) {
    executar(() => concluirTarefa(id))
  }

  function iniciarMudanca(id: number) {
    setMudandoId(id)
    setNovoPrazo(hojeISO())
  }

  function cancelarMudanca() {
    setMudandoId(null)
  }

  function salvarPrazo() {
    if (mudandoId === null) return
    const id = mudandoId
    executar(async () => {
      await mudarPrazo(id, novoPrazo)
      setMudandoId(null)
    })
  }

  function confirmarExclusao() {
    if (excluindoId === null) return
    const id = excluindoId
    setExcluindoId(null)
    executar(() => excluirTarefa(id))
  }

  return {
    lista,
    erro,
    mudandoId,
    novoPrazo,
    excluindoId,
    hoje: hojeISO(),
    setNovoPrazo,
    concluir,
    iniciarMudanca,
    cancelarMudanca,
    salvarPrazo,
    pedirExclusao: setExcluindoId,
    confirmarExclusao,
    cancelarExclusao: () => setExcluindoId(null),
  }
}
