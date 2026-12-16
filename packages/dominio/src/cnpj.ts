// CNPJ no painel: máscara enquanto digita e a mesma conta da API. Já aceita o
// CNPJ com letras (julho de 2026). A API confere de novo.

/** "11222333000181" vira "11.222.333/0001-81" (aceita digitação parcial). */
export function formatarCnpj(texto: string): string {
  const digitos = texto.toUpperCase().replace(/[^0-9A-Z]/g, '').slice(0, 14);
  const partes = [digitos.slice(0, 2), digitos.slice(2, 5), digitos.slice(5, 8), digitos.slice(8, 12), digitos.slice(12)];
  let out = partes[0];
  if (partes[1]) out += '.' + partes[1];
  if (partes[2]) out += '.' + partes[2];
  if (partes[3]) out += '/' + partes[3];
  if (partes[4]) out += '-' + partes[4];
  return out;
}

const PESOS = [6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2];

export function cnpjValido(texto: string): boolean {
  const digitos = texto.toUpperCase().replace(/[.\/\-\s]/g, '');
  if (!/^[0-9A-Z]{12}[0-9]{2}$/.test(digitos) || /^(.)\1{13}$/.test(digitos)) return false;
  const digito = (posicoes: number) => {
    const pesos = PESOS.slice(PESOS.length - posicoes);
    let soma = 0;
    for (let indice = 0; indice < posicoes; indice++) soma += (digitos.charCodeAt(indice) - 48) * pesos[indice];
    const resto = soma % 11;
    return resto < 2 ? 0 : 11 - resto;
  };
  return digito(12) === Number(digitos[12]) && digito(13) === Number(digitos[13]);
}
