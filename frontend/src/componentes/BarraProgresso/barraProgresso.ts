export function larguraDaBarra(percentual: number): string {
  return `${Math.min(100, Math.max(0, percentual))}%`
}
