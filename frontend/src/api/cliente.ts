import { hojeISO } from '../formatacao/datas'

export class ErroApi extends Error {}

export async function requisitar<T>(metodo: string, caminho: string, corpo?: unknown): Promise<T> {
  const separador = caminho.includes('?') ? '&' : '?'
  const temCorpo = corpo !== undefined
  const resposta = await fetch(`${caminho}${separador}data=${hojeISO()}`, {
    method: metodo,
    headers: temCorpo ? { 'Content-Type': 'application/json' } : undefined,
    body: temCorpo ? JSON.stringify(corpo) : undefined,
  })
  if (!resposta.ok) {
    let mensagem = 'Algo deu errado.'
    try {
      const dados = await resposta.json()
      if (typeof dados.erro === 'string') mensagem = dados.erro
    } catch {
      mensagem = 'Algo deu errado.'
    }
    throw new ErroApi(mensagem)
  }
  if (resposta.status === 204) return undefined as T
  return (await resposta.json()) as T
}

export function mensagemDeErro(erro: unknown): string {
  return erro instanceof ErroApi ? erro.message : 'Não foi possível falar com o servidor.'
}
