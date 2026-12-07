const formato = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 2 })
const formatoMoeda = new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

export function formatarNumero(valor: number): string {
  return formato.format(valor)
}

export function formatarQuantidade(valor: number, unidade: string): string {
  const rotulo = unidade.trim()
  if (rotulo === 'R$') {
    return `R$ ${Number.isInteger(valor) ? formatarNumero(valor) : formatoMoeda.format(valor)}`
  }
  const texto = formatarNumero(valor)
  if (rotulo === '') return texto
  return `${texto} ${rotulo}`
}

export function formatarVezes(valor: number): string {
  return `${formatarNumero(valor)} ${valor === 1 ? 'vez' : 'vezes'}`
}

export function formatarValor(valor: number, registro: 'fiz' | 'quantidade', unidade: string): string {
  return registro === 'fiz' ? formatarVezes(valor) : formatarQuantidade(valor, unidade)
}

export function numeroParaCampo(valor: number): string {
  return String(valor).replace('.', ',')
}

export function lerNumero(texto: string): number | null {
  let limpo = texto.trim().replace(/\s/g, '')
  if (limpo === '') return null
  if (limpo.includes(',')) {
    limpo = limpo.replace(/\./g, '').replace(',', '.')
  } else if (/^-?\d{1,3}(\.\d{3})+$/.test(limpo)) {
    limpo = limpo.replace(/\./g, '')
  }
  if (!/^-?\d+(\.\d+)?$/.test(limpo)) return null
  return Number(limpo)
}
