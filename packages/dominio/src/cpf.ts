// CPF no app: máscara enquanto digita e a mesma conta de dígitos que a API faz.
// A API confere de novo; isto só evita mandar um CPF que já sabemos que está errado.

/** "52998224725" vira "529.982.247-25" (aceita digitação parcial). */
export function formatarCpf(texto: string): string {
  const digitos = texto.replace(/\D/g, '').slice(0, 11);
  return digitos
    .replace(/^(\d{3})(\d)/, '$1.$2')
    .replace(/^(\d{3})\.(\d{3})(\d)/, '$1.$2.$3')
    .replace(/\.(\d{3})(\d{1,2})$/, '.$1-$2');
}

export function cpfValido(texto: string): boolean {
  const digitos = texto.replace(/\D/g, '');
  if (digitos.length !== 11 || /^(\d)\1{10}$/.test(digitos)) return false;
  const digito = (posicoes: number) => {
    let soma = 0;
    for (let indice = 0; indice < posicoes; indice++) soma += Number(digitos[indice]) * (posicoes + 1 - indice);
    const resto = (soma * 10) % 11;
    return resto === 10 ? 0 : resto;
  };
  return digito(9) === Number(digitos[9]) && digito(10) === Number(digitos[10]);
}
