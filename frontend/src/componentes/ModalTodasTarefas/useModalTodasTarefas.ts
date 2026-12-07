import { useCallback, useEffect, useState } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { desfazerConclusao, excluirTarefa, listarTarefas } from '../../api/tarefas'
import type { Tarefa } from '../../api/tipos'

export function useModalTodasTarefas(onAlterado: () => void) {
  const [lista, setLista] = useState<Tarefa[] | null>(null)
  const [erro, setErro] = useState('')
  const [editando, setEditando] = useState<Tarefa | null>(null)
  const [excluindoId, setExcluindoId] = useState<number | null>(null)

  const carregar = useCallback(async () => {
    try {
      setLista(await listarTarefas())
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

  function desfazer(id: number) {
    executar(() => desfazerConclusao(id))
  }

  function confirmarExclusao() {
    if (excluindoId === null) return
    const id = excluindoId
    setExcluindoId(null)
    executar(() => excluirTarefa(id))
  }

  function aoSalvar() {
    setEditando(null)
    carregar()
    onAlterado()
  }

  return {
    lista,
    erro,
    editando,
    excluindoId,
    editar: setEditando,
    fecharEdicao: () => setEditando(null),
    aoSalvar,
    desfazer,
    pedirExclusao: setExcluindoId,
    confirmarExclusao,
    cancelarExclusao: () => setExcluindoId(null),
  }
}
