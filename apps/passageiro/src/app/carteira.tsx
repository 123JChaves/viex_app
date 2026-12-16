import { ScrollView } from 'react-native';
import { reais } from '@viex/dominio';
import { Botao, Cabecalho, Cartao, CartaoEsqueleto, Erro, Esqueleto, Linha, Opcoes, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { useCarteira, VALORES_DE_RECARGA } from '../casos/useCarteira';
import { NovoCartao } from '../componentes/NovoCartao';

export default function CarteiraPassageiro() {
  const tema = useTema();
  const carteira = useCarteira();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Carteira" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 24 }}>
        <Cartao destaque>
          <Rotulo>Saldo VIEX</Rotulo>
          {carteira.saldo === null
            ? <Esqueleto largura="50%" altura={34} raio={10} style={{ marginVertical: 2 }} />
            : <Surgir><Titulo tamanho={32}>{reais(carteira.saldo)}</Titulo></Surgir>}
          <Texto suave tamanho={12}>Use o saldo para pagar corridas sem precisar de dinheiro ou cartão na hora.</Texto>
        </Cartao>

        <Rotulo cor={tema.textoSuave}>Recarregar com cartão de crédito</Rotulo>
        {carteira.carregando ? (
          <Esqueleto largura="60%" altura={40} raio={20} />
        ) : carteira.cartoes.length > 0 ? (
          <Opcoes
            opcoes={carteira.cartoes.map((cartao) => ({ valor: cartao.id, rotulo: `${cartao.bandeira.toUpperCase()} •••• ${cartao.final}` }))}
            valor={carteira.cartaoId}
            onChange={carteira.setCartaoId}
          />
        ) : (
          <Texto suave>Nenhum cartão cadastrado ainda.</Texto>
        )}
        <Opcoes
          opcoes={VALORES_DE_RECARGA.map((valor) => ({ valor: String(valor), rotulo: reais(valor) }))}
          valor={String(carteira.valor)}
          onChange={(texto) => carteira.setValor(Number(texto))}
        />
        {!carteira.simulacao && <CartaoEsqueleto valor={false} linhas={3} />}
        {carteira.simulacao && (
          <Cartao>
            <Linha rotulo="Cobrado no cartão" valor={reais(carteira.simulacao.cobrado)} />
            <Linha rotulo="Custo do cartão" valor={`− ${reais(carteira.simulacao.custoCartao)}`} />
            <Linha rotulo="Entra no seu saldo" valor={reais(carteira.simulacao.creditado)} cor={tema.dourado} />
          </Cartao>
        )}
        <Botao titulo="Recarregar" onPress={carteira.recarregar} carregando={carteira.ocupado} desabilitado={!carteira.cartaoId} />
        {carteira.aviso && <Texto forte style={{ color: tema.sucesso }}>{carteira.aviso}</Texto>}
        <Erro mensagem={carteira.erro} />

        <Rotulo cor={tema.textoSuave}>Adicionar cartão</Rotulo>
        <NovoCartao onAdicionar={carteira.adicionarCartao} />
      </ScrollView>
    </Tela>
  );
}
