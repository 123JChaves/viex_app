import { useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, Text, View } from 'react-native';
import { router } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { CAMPO_MOURAO, textoPendencias } from '@viex/dominio';
import { CartaoEsqueleto, Erro, fontes, Marca, useTema } from '@viex/ui';
import { MapaPosicao } from '@viex/ui/src/MapaCorrida';

import { usePainel } from '../casos/usePainel';
import { CartaoCorridaAtual, CartaoOferta } from '../componentes/CartoesDeCorrida';
import { MenuLateral } from '../componentes/MenuLateral';
import { Notificacoes, Sino, type Aviso } from '../componentes/Notificacoes';

// Verde do WhatsApp para ficar online; vermelho para sair.
const VERDE = '#1DA851';
const VERMELHO = '#C9302C';

export default function MotoristaInicio() {
  const tema = useTema();
  const painel = usePainel();
  const [menuAberto, setMenuAberto] = useState(false);
  const [avisosAbertos, setAvisosAbertos] = useState(false);
  const motorista = painel.motorista;
  const incompleto = !!motorista && motorista.pendencias.length > 0;

  async function finalizarEReceber() {
    const id = await painel.finalizar();
    if (id) router.push({ pathname: '/cobrar/[id]', params: { id } });
  }

  const avisos: Aviso[] = [];
  if (motorista && !motorista.aprovado) {
    avisos.push(incompleto
      ? { titulo: 'Complete seu cadastro', texto: `${textoPendencias(motorista.pendencias)}. Depois a VIEX confere e libera você.`, acao: { titulo: 'Completar cadastro', onPress: () => router.push('/cadastro') } }
      : { titulo: 'Cadastro em análise', texto: 'A VIEX está conferindo seus dados. Assim que aprovar, você já pode ficar online.' });
  }
  if (painel.metas?.bloqueado) avisos.push({ titulo: 'App bloqueado', texto: 'Sua pontuação de aceitação está abaixo de 70 pontos.', alerta: true });
  if (painel.metas && painel.metas.saldoCreditos <= 0) avisos.push({ titulo: 'Sem créditos', texto: 'Recarregue para voltar a receber corridas.', alerta: true, acao: { titulo: 'Recarregar', onPress: () => router.push('/carteira') } });
  if (painel.gpsNegado) avisos.push({ titulo: 'Localização desligada', texto: 'Permita a localização do VIEX nos ajustes do celular para receber corridas perto de você.', alerta: true });

  const emCorrida = !!painel.oferta || !!painel.atual;
  const botao = !motorista
    ? { texto: 'Carregando…', cor: tema.trilho, onPress: () => {}, ativo: false }
    : incompleto
      ? { texto: 'Complete seu cadastro', cor: tema.trilho, onPress: () => router.push('/cadastro'), ativo: true }
      : !motorista.aprovado
        ? { texto: 'Cadastro em análise', cor: tema.trilho, onPress: () => setAvisosAbertos(true), ativo: true }
        : painel.online
          ? { texto: 'Ficar offline', cor: VERMELHO, onPress: painel.alternarOnline, ativo: !emCorrida }
          : { texto: 'Ficar online', cor: VERDE, onPress: painel.alternarOnline, ativo: !emCorrida };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tema.fundo }} edges={['top', 'left', 'right']}>
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', paddingHorizontal: 16, paddingVertical: 6 }}>
        <Pressable accessibilityRole="button" accessibilityLabel="Abrir menu" onPress={() => setMenuAberto(true)} hitSlop={10}>
          <Marca altura={28} />
        </Pressable>
        <Sino quantos={avisos.length} onPress={() => setAvisosAbertos(true)} />
      </View>

      <View style={{ flex: 1 }}>
        {painel.carregando ? (
          <View style={{ padding: 20 }}><CartaoEsqueleto linhas={2} /></View>
        ) : emCorrida ? (
          <ScrollView contentContainerStyle={{ padding: 16, gap: 14 }}>
            {painel.oferta && <CartaoOferta oferta={painel.oferta} posicao={painel.posicao} onAceitar={painel.aceitar} onRecusar={painel.recusar} />}
            {painel.atual && <CartaoCorridaAtual corrida={painel.atual} posicao={painel.posicao} onCancelar={painel.cancelar} onIniciar={painel.iniciar} onFinalizar={finalizarEReceber} />}
          </ScrollView>
        ) : (
          <MapaPosicao posicao={painel.posicao ?? CAMPO_MOURAO} />
        )}
        {painel.erro && (
          <View style={{ position: 'absolute', left: 12, right: 12, top: 12, padding: 12, borderRadius: 12, backgroundColor: tema.fundo }}>
            <Erro mensagem={painel.erro} />
          </View>
        )}
      </View>

      <SafeAreaView edges={['bottom']} style={{ paddingHorizontal: 14, paddingTop: 10, paddingBottom: 10 }}>
        <Pressable accessibilityRole="button" accessibilityState={{ disabled: !botao.ativo }} disabled={!botao.ativo} onPress={botao.onPress}
          style={{ height: 60, borderRadius: 30, backgroundColor: botao.cor, opacity: botao.ativo ? 1 : 0.6, alignItems: 'center', justifyContent: 'center' }}>
          {painel.ocupado
            ? <ActivityIndicator color="#fff" />
            : <Text style={{ fontFamily: fontes.textoForte, fontSize: 18, color: '#fff' }}>{botao.texto}</Text>}
        </Pressable>
      </SafeAreaView>

      <MenuLateral aberto={menuAberto} aoFechar={() => setMenuAberto(false)} motorista={motorista} metas={painel.metas} aoSair={painel.sair} />
      <Notificacoes aberto={avisosAbertos} aoFechar={() => setAvisosAbertos(false)} avisos={avisos} />
    </SafeAreaView>
  );
}
