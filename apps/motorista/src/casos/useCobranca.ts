import { useCallback, useState } from 'react';
import { corridas, useAcao, useConsulta } from '@viex/api';
import { centavosDeTexto, limparValorDigitado, pagaNaHoraAoMotorista, textoDeCentavos } from '@viex/dominio';

/**
 * Caso de uso "receber do passageiro". O QR Pix só aparece se o motorista
 * pedir; ele cai direto na chave dele, com o valor final por padrão, e o
 * motorista pode editar o valor.
 */
export function useCobranca(id: string) {
  const buscar = useCallback(() => corridas.consultar(id), [id]);
  const consulta = useConsulta(buscar);
  const [comQr, setComQr] = useState(false);
  const [valorDigitado, setValorDigitado] = useState('');
  const [codigo, setCodigo] = useState<string | null>(null);
  const acao = useAcao();

  const corrida = consulta.dados;
  const valor = centavosDeTexto(valorDigitado);

  const gerar = async (centavos: number) => {
    setCodigo(null);
    const pixGerado = await acao.executar(() => corridas.pix(id, centavos));
    if (pixGerado) setCodigo(pixGerado.copiaECola);
  };

  const abrirQr = () => {
    if (!corrida) return;
    setComQr(true);
    setValorDigitado(textoDeCentavos(corrida.preco));
    gerar(corrida.preco);
  };

  const voltarAoValorDaCorrida = () => {
    if (!corrida) return;
    setValorDigitado(textoDeCentavos(corrida.preco));
    gerar(corrida.preco);
  };

  return {
    corrida,
    podeReceberPorQr: !!corrida && pagaNaHoraAoMotorista(corrida.formaPagamento),
    comQr, abrirQr,
    fecharQr: () => { setComQr(false); setCodigo(null); },
    valorDigitado, digitarValor: (texto: string) => setValorDigitado(limparValorDigitado(texto)),
    valorEditado: !!corrida && valor > 0 && valor !== corrida.preco,
    valorValido: valor > 0,
    gerarComValorDigitado: () => gerar(valor),
    voltarAoValorDaCorrida,
    codigo,
    erro: acao.erro ?? consulta.erro,
  };
}
