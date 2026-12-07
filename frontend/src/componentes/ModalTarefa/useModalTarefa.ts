import { useState } from 'react'
import type { FormEvent } from 'react'
import { mensagemDeErro } from '../../api/cliente'
import { criarTarefa, editarTarefa } from '../../api/tarefas'
import type { EntradaTarefa, FormaRegistro, Meta, Tarefa, TipoMeta, TipoTarefa } from '../../api/tipos'
import { hojeISO } from '../../formatacao/datas'
import { lerNumero, numeroParaCampo } from '../../formatacao/numeros'

export type OpcaoMeta = 'nenhuma' | TipoMeta

export interface Formulario {
  nome: string
  tipo: TipoTarefa
  registro: FormaRegistro
  unidade: string
  dias: number[]
  prazo: string
  metaTipo: OpcaoMeta
  metaValor: string
  metaDataInicial: string
  metaDataFinal: string
  metaValorInicial: string
}

function formularioInicial(tarefa?: Tarefa): Formulario {
  if (!tarefa) {
    return {
      nome: '',
      tipo: 'diaria',
      registro: 'fiz',
      unidade: '',
      dias: [],
      prazo: '',
      metaTipo: 'nenhuma',
      metaValor: '',
      metaDataInicial: hojeISO(),
      metaDataFinal: '',
      metaValorInicial: '',
    }
  }
  const meta = tarefa.meta
  return {
    nome: tarefa.nome,
    tipo: tarefa.tipo,
    registro: tarefa.registro,
    unidade: tarefa.unidade,
    dias: tarefa.dias,
    prazo: tarefa.prazo ?? '',
    metaTipo: meta ? meta.tipo : 'nenhuma',
    metaValor: meta ? numeroParaCampo(meta.valor) : '',
    metaDataInicial: meta?.dataInicial ?? hojeISO(),
    metaDataFinal: meta?.dataFinal ?? '',
    metaValorInicial: meta && meta.valorInicial !== 0 ? numeroParaCampo(meta.valorInicial) : '',
  }
}

export function opcoesDeMeta(formulario: Formulario): OpcaoMeta[] {
  if (formulario.tipo !== 'unica') return ['nenhuma', 'mensal', 'longa']
  if (formulario.registro === 'quantidade' && formulario.prazo !== '') return ['nenhuma', 'longa']
  return []
}

export function useModalTarefa(tarefa: Tarefa | undefined, onSalvo: () => void) {
  const [formulario, setFormulario] = useState<Formulario>(() => formularioInicial(tarefa))
  const [erro, setErro] = useState('')
  const [salvando, setSalvando] = useState(false)
  const [confirmandoRemocao, setConfirmandoRemocao] = useState(false)
  const editando = tarefa !== undefined
  const opcoesMeta = opcoesDeMeta(formulario)
  const metaAtiva = opcoesMeta.includes(formulario.metaTipo) ? formulario.metaTipo : 'nenhuma'

  function atualizar<K extends keyof Formulario>(campo: K, valor: Formulario[K]) {
    setFormulario((atual) => ({ ...atual, [campo]: valor }))
  }

  function alternarDia(dia: number) {
    setFormulario((atual) => ({
      ...atual,
      dias: atual.dias.includes(dia) ? atual.dias.filter((d) => d !== dia) : [...atual.dias, dia].sort((a, b) => a - b),
    }))
  }

  function montarMeta(): Meta | null | string {
    if (metaAtiva === 'nenhuma') return null
    const valor = lerNumero(formulario.metaValor)
    if (valor === null) return 'Informe o valor da meta.'
    if (metaAtiva === 'mensal') {
      return { tipo: 'mensal', valor, valorInicial: 0, dataInicial: null, dataFinal: null }
    }
    let valorInicial = 0
    if (formulario.metaValorInicial.trim() !== '') {
      const lido = lerNumero(formulario.metaValorInicial)
      if (lido === null) return 'Valor inicial inválido.'
      valorInicial = lido
    }
    return {
      tipo: 'longa',
      valor,
      valorInicial,
      dataInicial: formulario.metaDataInicial || null,
      dataFinal: formulario.tipo === 'unica' ? null : formulario.metaDataFinal || null,
    }
  }

  async function enviar(removerMeta: boolean) {
    const meta = removerMeta ? null : montarMeta()
    if (typeof meta === 'string') {
      setErro(meta)
      return
    }
    const entrada: EntradaTarefa = {
      nome: formulario.nome,
      unidade: formulario.registro === 'quantidade' ? formulario.unidade : '',
      dias: formulario.tipo === 'dias_fixos' ? formulario.dias : [],
      prazo: formulario.tipo === 'unica' && formulario.prazo !== '' ? formulario.prazo : null,
      meta,
    }
    if (!editando) {
      entrada.tipo = formulario.tipo
      entrada.registro = formulario.registro
    }
    setSalvando(true)
    try {
      if (tarefa) {
        await editarTarefa(tarefa.id, entrada)
      } else {
        await criarTarefa(entrada)
      }
      onSalvo()
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setSalvando(false)
    }
  }

  function salvar(evento: FormEvent) {
    evento.preventDefault()
    setErro('')
    const removendoPrazoComMeta =
      tarefa !== undefined && tarefa.tipo === 'unica' && tarefa.meta !== null && formulario.prazo === ''
    if (removendoPrazoComMeta) {
      setConfirmandoRemocao(true)
      return
    }
    enviar(false)
  }

  function confirmarRemocao() {
    setConfirmandoRemocao(false)
    enviar(true)
  }

  return {
    formulario,
    editando,
    erro,
    salvando,
    opcoesMeta,
    metaAtiva,
    confirmandoRemocao,
    hoje: hojeISO(),
    atualizar,
    alternarDia,
    salvar,
    confirmarRemocao,
    cancelarRemocao: () => setConfirmandoRemocao(false),
  }
}
