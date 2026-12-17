import { useState } from 'react';
import { Pressable, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { CAMPO_MOURAO, textoPendencias } from '@viex/dominio';
import { CartaoEsqueleto, Erro, Marca, Texto, useTema } from '@viex/ui';
import { MapaPosicao } from '@viex/ui/src/MapaCorrida';

import { usePainel } from '../casos/usePainel';
import { usePendencias } from '../casos/usePendencias';
import { BotaoLigar } from '../componentes/BotaoLigar';
import { BotaoOnline } from '../componentes/BotaoOnline';
import { CartaoCorridaAtual, CartaoOferta } from '../componentes/CartoesDeCorrida';
import { IconePendencias } from '../componentes/IconePendencias';
import { MenuLateral } from '../componentes/MenuLateral';
import { Notificacoes, Sino, type Aviso } from '../componentes/Notificacoes';

// Verde do WhatsApp para ficar online; vermelho para sair.
const VERDE = '#1DA851';
const VERMELHO = '#C9302C';
// Teste de visual: 'redondo' = botão de ligar/desligar sobre o mapa;
// 'barra' = botão largo embaixo. Para voltar, troque para 'barra'.
const ESTILO_DO_BOTAO: 'redondo' | 'barra' = 'redondo';

export default function MotoristaInicio() {
  const tema = useTema();
  const painel = usePainel();
  const { pendencias } = usePendencias();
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
  // Abrir a corrida com o passageiro no carro: só online, sem corrida e aprovado.
  const podeAbrirCorrida = !!motorista?.aprovado && painel.online && !emCorrida && !painel.ocupado;
  const abrirCorrida = () => router.push('/nova-corrida');
  const botao = !motorista
    ? { texto: 'Carregando…', legenda: 'Carregando…', cor: tema.trilho, onPress: () => {}, ativo: false }
    : incompleto
      ? { texto: 'Complete seu cadastro', legenda: 'Complete seu cadastro', cor: tema.trilho, onPress: () => router.push('/cadastro'), ativo: true }
      : !motorista.aprovado
        ? { texto: 'Cadastro em análise', legenda: 'Cadastro em análise', cor: tema.trilho, onPress: () => setAvisosAbertos(true), ativo: true }
        : painel.online
          ? { texto: 'Ficar offline', legenda: 'Online', cor: VERMELHO, corEstado: VERDE, onPress: painel.alternarOnline, ativo: !emCorrida }
          : { texto: 'Ficar online', legenda: 'Offline', cor: VERDE, corEstado: VERMELHO, onPress: painel.alternarOnline, ativo: !emCorrida };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tema.fundo }} edges={['top', 'left', 'right']}>
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', paddingHorizontal: 16, paddingVertical: 6 }}>
        <Pressable accessibilityRole="button" accessibilityLabel="Abrir menu" onPress={() => setMenuAberto(true)} hitSlop={10}>
          <Marca altura={28} />
        </Pressable>
        <View style={{ flexDirection: 'row', gap: 10 }}>
          {!!motorista?.aprovado && <IconePendencias quantas={pendencias.length} onPress={() => router.push('/pendencias')} />}
          <Sino quantos={avisos.length} onPress={() => setAvisosAbertos(true)} />
        </View>
      </View>

      <View style={{ flex: 1 }}>
        {painel.carregando ? (
          <View style={{ padding: 20 }}><CartaoEsqueleto linhas={2} /></View>
        ) : emCorrida ? (
          <ScrollView contentContainerStyle={{ padding: 16, gap: 14, paddingBottom: ESTILO_DO_BOTAO === 'redondo' ? 140 : 16 }}>
            {painel.oferta && <CartaoOferta oferta={painel.oferta} posicao={painel.posicao} onAceitar={painel.aceitar} onRecusar={painel.recusar} />}
            {painel.atual && <CartaoCorridaAtual corrida={painel.atual} posicao={painel.posicao} onCancelar={painel.cancelar} onIniciar={painel.iniciar} onFinalizar={finalizarEReceber} />}
          </ScrollView>
        ) : (
          <MapaPosicao posicao={painel.posicao ?? CAMPO_MOURAO} />
        )}
        {podeAbrirCorrida && (
          <Pressable accessibilityRole="button" accessibilityLabel="Abrir maçaneta" onPress={abrirCorrida}
            style={({ pressed }) => ({
              position: 'absolute', top: 12, right: 12, height: 44, paddingHorizontal: 20, borderRadius: 22,
              alignItems: 'center', justifyContent: 'center', backgroundColor: tema.botao, opacity: pressed ? 0.85 : 1,
              shadowColor: '#000', shadowOpacity: 0.2, shadowRadius: 6, shadowOffset: { width: 0, height: 2 }, elevation: 4,
            })}>
            <Texto forte style={{ color: tema.botaoTexto }}>Abrir Corrida</Texto>
          </Pressable>
        )}
        {painel.erro && (
          <View style={{ position: 'absolute', left: 12, right: 12, top: 12, padding: 12, borderRadius: 12, backgroundColor: tema.fundo }}>
            <Erro mensagem={painel.erro} />
          </View>
        )}
      </View>

      {ESTILO_DO_BOTAO === 'barra' ? (
        <SafeAreaView edges={['bottom']} style={{ paddingHorizontal: 14, paddingTop: 10, paddingBottom: 10 }}>
          <BotaoOnline texto={botao.texto} cor={botao.cor} ativo={botao.ativo} ocupado={painel.ocupado} onPress={botao.onPress} />
        </SafeAreaView>
      ) : (
        <SafeAreaView edges={['bottom']} pointerEvents="box-none" style={{ position: 'absolute', left: 0, right: 0, bottom: 0, alignItems: 'center', paddingBottom: 18 }}>
          <BotaoLigar legenda={botao.legenda} cor={botao.corEstado ?? botao.cor} ativo={botao.ativo} ocupado={painel.ocupado} onPress={botao.onPress} />
        </SafeAreaView>
      )}


      <MenuLateral aberto={menuAberto} aoFechar={() => setMenuAberto(false)} aoSair={painel.sair} motorista={motorista} aoTrocarFoto={() => painel.recarregar()} />
      <Notificacoes aberto={avisosAbertos} aoFechar={() => setAvisosAbertos(false)} avisos={avisos} />
    </SafeAreaView>
  );
}
