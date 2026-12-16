import { Image, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { reais } from '@viex/dominio';
import { Botao, Cabecalho, Campo, Cartao, CartaoEsqueleto, Erro, Esqueleto, Linha, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { useCarteiraEMetas } from '../casos/useCarteiraEMetas';
import { MetasDeBonificacao } from '../componentes/MetasDeBonificacao';

export default function CarteiraEMetas() {
  const tema = useTema();
  const carteira = useCarteiraEMetas();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Carteira e metas" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 20 }}>
        <Cartao destaque style={{ overflow: 'hidden' }}>
          <Image source={tema.marca} style={{ position: 'absolute', right: -40, bottom: -30, width: 200, height: 112, opacity: 0.12 }} />
          <Rotulo>Saldo de créditos</Rotulo>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
            {carteira.metas
              ? <Surgir><Titulo tamanho={32}>{reais(carteira.metas.saldoCreditos)}</Titulo></Surgir>
              : <Esqueleto largura="45%" altura={34} raio={10} />}
            <View style={{ width: 130 }}><Botao titulo="Recarregar" onPress={carteira.recarregarCreditos} /></View>
          </View>
          <Texto suave tamanho={12}>Descontado a cada corrida realizada.</Texto>
        </Cartao>

        {carteira.metas ? (
          <Surgir>
            <Cartao>
              <Rotulo cor={tema.textoSuave}>Movimento</Rotulo>
              <Linha rotulo="Taxas VIEX descontadas" valor={`− ${reais(carteira.totais.taxas)}`} />
              <Linha rotulo="Corridas faturadas (crédito)" valor={reais(carteira.totais.faturadas)} />
              <Linha rotulo="Repasse" valor="[regra a definir]" cor={tema.dourado} />
            </Cartao>
          </Surgir>
        ) : <CartaoEsqueleto valor={false} linhas={3} />}

        <Cartao>
          <Rotulo cor={tema.textoSuave}>Chave Pix para receber</Rotulo>
          <Texto suave tamanho={12}>O QR de cada corrida paga em Pix cai direto nesta chave.</Texto>
          <Campo rotulo="Chave Pix" placeholder="CPF, e-mail, celular ou chave aleatória" valor={carteira.chave} onChange={carteira.setChave} />
          <Botao titulo={carteira.chaveJaSalva ? 'Chave salva' : 'Salvar chave'} variante="contorno" onPress={carteira.salvarChavePix} desabilitado={!carteira.chave.trim() || carteira.chaveJaSalva} />
        </Cartao>

        <Rotulo cor={tema.textoSuave}>Metas de bonificação</Rotulo>
        {carteira.metas
          ? <Surgir style={{ gap: 14 }}><MetasDeBonificacao metas={carteira.metas} /></Surgir>
          : [0, 1, 2].map((indice) => <CartaoEsqueleto key={indice} valor={false} linhas={2} />)}
        <Erro mensagem={carteira.erro} />
        <Botao titulo="Ver extrato de ganhos" onPress={() => router.push('/extrato')} />
      </ScrollView>
    </Tela>
  );
}
