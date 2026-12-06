const meses = [
  'janeiro',
  'fevereiro',
  'março',
  'abril',
  'maio',
  'junho',
  'julho',
  'agosto',
  'setembro',
  'outubro',
  'novembro',
  'dezembro',
]

function doisDigitos(numero: number): string {
  return String(numero).padStart(2, '0')
}

export function dataISO(data: Date): string {
  return `${data.getFullYear()}-${doisDigitos(data.getMonth() + 1)}-${doisDigitos(data.getDate())}`
}

export function hojeISO(): string {
  return dataISO(new Date())
}

export function mesAtual(): string {
  return hojeISO().slice(0, 7)
}

export function partes(iso: string): { ano: number; mes: number; dia: number } {
  const [ano, mes, dia] = iso.split('-').map(Number)
  return { ano, mes, dia: dia ?? 1 }
}

export function diaMes(iso: string): string {
  const { mes, dia } = partes(iso)
  return `${doisDigitos(dia)}/${doisDigitos(mes)}`
}

export function nomeDoMes(mesISO: string): string {
  const { ano, mes } = partes(mesISO)
  return `${meses[mes - 1]} de ${ano}`
}

export function somarMeses(mesISO: string, quantidade: number): string {
  const { ano, mes } = partes(mesISO)
  const data = new Date(ano, mes - 1 + quantidade, 1)
  return `${data.getFullYear()}-${doisDigitos(data.getMonth() + 1)}`
}

export function diaDaSemana(iso: string): number {
  const { ano, mes, dia } = partes(iso)
  return new Date(ano, mes - 1, dia).getDay()
}

export function numeroDoDia(iso: string): number {
  return partes(iso).dia
}
