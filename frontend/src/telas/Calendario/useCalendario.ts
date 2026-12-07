import { useCallback, useEffect, useState } from 'react'
import { buscarCalendario } from '../../api/calendario'
import { mensagemDeErro } from '../../api/cliente'
import { desmarcar, listarTarefas, registrar } from '../../api/tarefas'
import type { Calendario, DiaCalendario, Tarefa } from '../../api/tipos'
import { diaDaSemana, mesAtual, nomeDoMes, somarMeses } from '../../formatacao/datas'
import { formatarNumero } from '../../formatacao/numeros'

export function useCalendario() {
  const [tarefas, setTarefas] = useState<Tarefa[] | null>(null)
  const [selecionadaId, setSelecionadaId] = useState<number | null>(null)
  const [mes, setMes] = useState(mesAtual())
  const [calendario, setCalendario] = useState<Calendario | null>(null)
  const [erro, setErro] = useState('')
  const [diaAberto, setDiaAberto] = useState<DiaCalendario | null>(null)

  useEffect(() => {
    listarTarefas()
      .then((lista) => {
        const visiveis = lista.filter((tarefa) => tarefa.tipo !== 'unica' || tarefa.meta !== null)
        setTarefas(visiveis)
        if (visiveis.length > 0) setSelecionadaId(visiveis[0].id)
      })
      .catch((e) => setErro(mensagemDeErro(e)))
  }, [])

  const carregar = useCallback(async () => {
    if (selecionadaId === null) return
    try {
      setCalendario(await buscarCalendario(selecionadaId, mes))
      setErro('')
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }, [selecionadaId, mes])

  useEffect(() => {
    carregar()
  }, [carregar])

  async function clicarDia(dia: DiaCalendario) {
    if (!dia.clicavel || !calendario) return
    if (calendario.tarefa.registro === 'quantidade') {
      setDiaAberto(dia)
      return
    }
    try {
      if (dia.marcado) {
        await desmarcar(calendario.tarefa.id, dia.data)
      } else {
        await registrar(calendario.tarefa.id, dia.data)
      }
      await carregar()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  function selecionar(valor: string) {
    setSelecionadaId(Number(valor))
    setCalendario(null)
  }

  const vazios = calendario && calendario.dias.length > 0 ? diaDaSemana(calendario.dias[0].data) : 0
  const percentual = calendario?.meta
    ? `${formatarNumero(Math.round(calendario.meta.percentual))}% ${calendario.meta.tipo === 'mensal' ? 'da meta do mês' : 'da meta'}`
    : ''

  return {
    tarefas,
    selecionadaId,
    calendario,
    erro,
    diaAberto,
    vazios: Array.from({ length: vazios }, (_, indice) => indice),
    nomeMes: nomeDoMes(mes),
    percentual,
    carregar,
    selecionar,
    clicarDia,
    mesAnterior: () => setMes((atual) => somarMeses(atual, -1)),
    proximoMes: () => setMes((atual) => somarMeses(atual, 1)),
    fecharDia: () => setDiaAberto(null),
  }
}
