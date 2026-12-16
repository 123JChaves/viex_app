// Formatação e leitura de valores em reais. A API trabalha em centavos.

/** 1234 → "R$ 12,34" */
export const reais = (centavos: number) =>
  (centavos / 100).toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' });

/** 1234 → "12,34" (para campos editáveis) */
export const textoDeCentavos = (centavos: number) => (centavos / 100).toFixed(2).replace('.', ',');

/** "1.234,56" → 123456. Vazio ou inválido → 0. */
export function centavosDeTexto(texto: string): number {
  const numero = Number(texto.replace(/\./g, '').replace(',', '.'));
  return Number.isFinite(numero) && numero > 0 ? Math.round(numero * 100) : 0;
}

/** Deixa só dígitos e vírgula enquanto a pessoa digita um valor. */
export const limparValorDigitado = (texto: string) => texto.replace(/[^\d,]/g, '');
