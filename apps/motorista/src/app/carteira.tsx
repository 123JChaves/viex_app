import { Image, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { reais } from '@viex/dominio';
import { Botao, Cabecalho, Campo, Cartao, CartaoEsqueleto, Erro, Esqueleto, Linha, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { useCarteiraEMetas } from '../casos/useCarteiraEMetas';
import { MetasDeBonificacao } from '../componentes/MetasDeBonificacao';

export default function CarteiraEMetas() {
  const t = useTema();
  const c = useCarteiraEMetas();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Carteira e metas" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 20 }}>
        <Cartao destaque style={{ overflow: 'hidden' }}>
          <Image source={t.marca} style={{ position: 'absolute', right: -40, bottom: -30, width: 200, height: 112, opacity: 0.12 }} />
          <Rotulo>Saldo de créditos</Rotulo>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
            {c.metas
              ? <Surgir><Titulo tamanho={32}>{reais(c.metas.saldoCreditos)}</Titulo></Surgir>
              : <Esqueleto largura="45%" altura={34} raio={10} />}
            <View style={{ width: 130 }}><Botao titulo="Recarregar" onPress={c.recarregarCreditos} /></View>
          </View>
          <Texto suave tamanho={12}>Descontado a cada corrida realizada.</Texto>
        </Cartao>

        {c.metas ? (
          <Surgir>
            <Cartao>
              <Rotulo cor={t.textoSuave}>Movimento</Rotulo>
              <Linha rotulo="Taxas VIEX descontadas" valor={`− ${reais(c.totais.taxas)}`} />
              <Linha rotulo="Corridas faturadas (crédito)" valor={reais(c.totais.faturadas)} />
              <Linha rotulo="Repasse" valor="[regra a definir]" cor={t.dourado} />
            </Cartao>
          </Surgir>
        ) : <CartaoEsqueleto valor={false} linhas={3} />}

        <Cartao>
          <Rotulo cor={t.textoSuave}>Chave Pix para receber</Rotulo>
          <Texto suave tamanho={12}>O QR de cada corrida paga em Pix cai direto nesta chave.</Texto>
          <Campo rotulo="Chave Pix" placeholder="CPF, e-mail, celular ou chave aleatória" valor={c.chave} onChange={c.setChave} />
          <Botao titulo={c.chaveJaSalva ? 'Chave salva' : 'Salvar chave'} variante="contorno" onPress={c.salvarChavePix} desabilitado={!c.chave.trim() || c.chaveJaSalva} />
        </Cartao>

        <Rotulo cor={t.textoSuave}>Metas de bonificação</Rotulo>
        {c.metas
          ? <Surgir style={{ gap: 14 }}><MetasDeBonificacao metas={c.metas} /></Surgir>
          : [0, 1, 2].map((i) => <CartaoEsqueleto key={i} valor={false} linhas={2} />)}
        <Erro mensagem={c.erro} />
        <Botao titulo="Ver extrato de ganhos" onPress={() => router.push('/extrato')} />
      </ScrollView>
    </Tela>
  );
}
