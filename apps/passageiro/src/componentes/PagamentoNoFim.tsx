import { useState } from 'react';
import { nomeFormaPagamento, reais, type Corrida } from '@viex/dominio';
import { Botao, Cartao, QrPix, Texto, Titulo } from '@viex/ui';

/** Como pagar quando a corrida termina, conforme a forma escolhida. */
export function PagamentoNoFim({ corrida, pix, gerarPix }: { corrida: Corrida; pix: string | null; gerarPix: () => void }) {
  const [verQr, setVerQr] = useState(false);
  const { formaPagamento: forma, preco } = corrida;

  if (forma === 'pix_motorista') {
    return (
      <Cartao>
        <Titulo tamanho={17}>Pague com Pix</Titulo>
        <Texto suave>O valor vai direto para a conta do motorista. Ele também pode mostrar o QR no celular dele.</Texto>
        {!verQr && <Botao titulo="Pagar por QR code" variante="contorno" onPress={() => { setVerQr(true); gerarPix(); }} />}
        {verQr && (pix ? <QrPix codigo={pix} tamanho={180} /> : <Texto suave>Gerando QR…</Texto>)}
      </Cartao>
    );
  }
  if (forma === 'dinheiro' || forma === 'debito' || forma === 'credito') {
    return (
      <Cartao>
        <Titulo tamanho={17}>Pague ao motorista</Titulo>
        <Texto suave>
          {forma === 'dinheiro'
            ? `Entregue ${reais(preco)} em dinheiro ao motorista.`
            : `Pague ${reais(preco)} na maquininha do motorista (${nomeFormaPagamento[forma].toLowerCase()}).`}
        </Texto>
      </Cartao>
    );
  }
  if (forma === 'saldo') return <Texto suave>Pago com o seu saldo VIEX. Nada a acertar com o motorista.</Texto>;
  return null;
}
