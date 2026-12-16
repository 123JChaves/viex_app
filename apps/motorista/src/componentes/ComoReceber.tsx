import { creditoAoMotorista, nomeFormaPagamento, reais, type Corrida } from '@viex/dominio';
import { Cartao, Linha, Texto, Titulo, useTema } from '@viex/ui';

/** Orientação ao motorista sobre como receber, conforme a forma de pagamento. */
export function ComoReceber({ corrida }: { corrida: Corrida }) {
  const tema = useTema();
  const { formaPagamento: forma, preco } = corrida;
  switch (forma) {
    case 'pix_motorista':
      return (
        <Cartao>
          <Titulo tamanho={17}>Pix direto na sua conta</Titulo>
          <Linha rotulo="Valor da corrida" valor={reais(preco)} />
          <Texto suave>O passageiro escolheu pagar com Pix. Se ele já pagou, é só concluir.</Texto>
        </Cartao>
      );
    case 'dinheiro':
      return (
        <Cartao>
          <Titulo tamanho={17}>Receba em dinheiro</Titulo>
          <Linha rotulo="Valor da corrida" valor={reais(preco)} />
          <Texto suave>Confira o troco antes de o passageiro sair.</Texto>
        </Cartao>
      );
    case 'debito':
    case 'credito':
      return (
        <Cartao>
          <Titulo tamanho={17}>Passe na sua maquininha</Titulo>
          <Linha rotulo={nomeFormaPagamento[forma]} valor={reais(preco)} />
          <Texto suave>O passageiro paga com o cartão dele na sua maquininha. Nada passa pela VIEX.</Texto>
        </Cartao>
      );
    case 'saldo':
    case 'faturada':
      return (
        <Cartao>
          <Titulo tamanho={17}>{forma === 'saldo' ? 'Pago com saldo VIEX' : 'Corrida faturada'}</Titulo>
          <Linha rotulo="Creditado na sua carteira" valor={reais(creditoAoMotorista(corrida))} cor={tema.sucesso} />
          <Texto suave>{forma === 'saldo' ? 'Nada a cobrar do passageiro.' : 'A empresa paga a VIEX. Nada a cobrar do passageiro.'}</Texto>
        </Cartao>
      );
  }
}
