import { ScrollView } from 'react-native';
import { reais } from '@viex/dominio';
import { Botao, Cabecalho, Cartao, CartaoEsqueleto, Erro, Esqueleto, Linha, Opcoes, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { useCarteira, VALORES_DE_RECARGA } from '../casos/useCarteira';
import { NovoCartao } from '../componentes/NovoCartao';

export default function CarteiraPassageiro() {
  const t = useTema();
  const c = useCarteira();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Carteira" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 24 }}>
        <Cartao destaque>
          <Rotulo>Saldo VIEX</Rotulo>
          {c.saldo === null
            ? <Esqueleto largura="50%" altura={34} raio={10} style={{ marginVertical: 2 }} />
            : <Surgir><Titulo tamanho={32}>{reais(c.saldo)}</Titulo></Surgir>}
          <Texto suave tamanho={12}>Use o saldo para pagar corridas sem precisar de dinheiro ou cartão na hora.</Texto>
        </Cartao>

        <Rotulo cor={t.textoSuave}>Recarregar com cartão de crédito</Rotulo>
        {c.carregando ? (
          <Esqueleto largura="60%" altura={40} raio={20} />
        ) : c.cartoes.length > 0 ? (
          <Opcoes
            opcoes={c.cartoes.map((k) => ({ valor: k.id, rotulo: `${k.bandeira.toUpperCase()} •••• ${k.final}` }))}
            valor={c.cartaoId}
            onChange={c.setCartaoId}
          />
        ) : (
          <Texto suave>Nenhum cartão cadastrado ainda.</Texto>
        )}
        <Opcoes
          opcoes={VALORES_DE_RECARGA.map((v) => ({ valor: String(v), rotulo: reais(v) }))}
          valor={String(c.valor)}
          onChange={(v) => c.setValor(Number(v))}
        />
        {!c.simulacao && <CartaoEsqueleto valor={false} linhas={3} />}
        {c.simulacao && (
          <Cartao>
            <Linha rotulo="Cobrado no cartão" valor={reais(c.simulacao.cobrado)} />
            <Linha rotulo="Custo do cartão" valor={`− ${reais(c.simulacao.custoCartao)}`} />
            <Linha rotulo="Entra no seu saldo" valor={reais(c.simulacao.creditado)} cor={t.dourado} />
          </Cartao>
        )}
        <Botao titulo="Recarregar" onPress={c.recarregar} carregando={c.ocupado} desabilitado={!c.cartaoId} />
        {c.aviso && <Texto forte style={{ color: t.sucesso }}>{c.aviso}</Texto>}
        <Erro mensagem={c.erro} />

        <Rotulo cor={t.textoSuave}>Adicionar cartão</Rotulo>
        <NovoCartao onAdicionar={c.adicionarCartao} />
      </ScrollView>
    </Tela>
  );
}
