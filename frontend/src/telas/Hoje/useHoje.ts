import { useCallback, useEffect, useState } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { buscarHoje, concluirTarefa, desfazerConclusao, desmarcar, registrar } from '../../api/tarefas'
import type { Hoje, ItemHoje } from '../../api/tipos'
import { hojeISO } from '../../formatacao/datas'

export function useHoje() {
  const [dados, setDados] = useState<Hoje | null>(null)
  const [erro, setErro] = useState('')
  const [outrasAbertas, setOutrasAbertas] = useState(false)
  const [criando, setCriando] = useState(false)
  const [vendoTodas, setVendoTodas] = useState(false)
  const [vendoAtrasadas, setVendoAtrasadas] = useState(false)
  const [lancamentosDe, setLancamentosDe] = useState<ItemHoje | null>(null)

  const carregar = useCallback(async () => {
    try {
      setDados(await buscarHoje())
      setErro('')
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }, [])

  useEffect(() => {
    carregar()
  }, [carregar])

  async function executar(acao: () => Promise<void>): Promise<boolean> {
    try {
      await acao()
      await carregar()
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    }
  }

  function alternar(item: ItemHoje) {
    if (item.tipo === 'unica') {
      executar(() => (item.concluida ? desfazerConclusao(item.id) : concluirTarefa(item.id)))
      return
    }
    executar(() => (item.feitoHoje ? desmarcar(item.id, hojeISO()) : registrar(item.id, hojeISO())))
  }

  function registrarValor(item: ItemHoje, valor: number) {
    return executar(() => registrar(item.id, hojeISO(), valor))
  }

  function concluir(item: ItemHoje) {
    executar(() => concluirTarefa(item.id))
  }

  function desfazer(item: ItemHoje) {
    executar(() => desfazerConclusao(item.id))
  }

  function aoCriar() {
    setCriando(false)
    carregar()
  }

  function fecharAtrasadas() {
    setVendoAtrasadas(false)
    carregar()
  }

  return {
    dados,
    erro,
    outrasAbertas,
    criando,
    vendoTodas,
    vendoAtrasadas,
    lancamentosDe,
    hoje: hojeISO(),
    carregar,
    alternar,
    registrarValor,
    concluir,
    desfazer,
    alternarOutras: () => setOutrasAbertas((aberto) => !aberto),
    abrirCriacao: () => setCriando(true),
    fecharCriacao: () => setCriando(false),
    aoCriar,
    abrirTodas: () => setVendoTodas(true),
    fecharTodas: () => setVendoTodas(false),
    abrirAtrasadas: () => setVendoAtrasadas(true),
    fecharAtrasadas,
    abrirLancamentos: setLancamentosDe,
    fecharLancamentos: () => setLancamentosDe(null),
  }
}
