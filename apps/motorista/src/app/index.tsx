import { Pressable, View } from 'react-native';
import { router } from 'expo-router';
import { CAMPO_MOURAO, nomeCategoria, reais, textoPendencias } from '@viex/dominio';
import { Botao, Cartao, CartaoEsqueleto, Erro, Esqueleto, Marca, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { MapaPosicao } from '@viex/ui/src/MapaCorrida';

import { usePainel } from '../casos/usePainel';
import { CartaoCorridaAtual, CartaoOferta } from '../componentes/CartoesDeCorrida';

export default function MotoristaInicio() {
  const tema = useTema();
  const painel = usePainel();

  async function finalizarEReceber() {
    const id = await painel.finalizar();
    if (id) router.push({ pathname: '/cobrar/[id]', params: { id } });
  }

  return (
    <Tela>
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
          <Marca altura={26} />
          <Rotulo cor={tema.textoSuave}>Motorista</Rotulo>
        </View>
        {painel.motorista ? <Texto forte style={{ color: tema.dourado }}>{nomeCategoria(painel.motorista.categoria)}</Texto> : <Esqueleto largura={70} altura={16} />}
      </View>

      {painel.motorista && !painel.motorista.aprovado && (painel.motorista.pendencias.length > 0 ? (
        <Cartao style={{ borderWidth: 1, borderColor: tema.dourado, gap: 8 }}>
          <Texto forte style={{ color: tema.dourado }}>Complete seu cadastro</Texto>
          <Texto suave>Olá, {painel.motorista.nome.split(' ')[0]}! {textoPendencias(painel.motorista.pendencias)}. Depois a VIEX confere e libera você.</Texto>
          <Botao titulo="Completar cadastro" onPress={() => router.push('/cadastro')} />
        </Cartao>
      ) : (
        <Cartao style={{ borderWidth: 1, borderColor: tema.dourado, gap: 4 }}>
          <Texto forte style={{ color: tema.dourado }}>Cadastro em análise</Texto>
          <Texto suave>Olá, {painel.motorista.nome.split(' ')[0]}! A VIEX está conferindo seus dados. Assim que aprovar, você já pode ficar online.</Texto>
        </Cartao>
      ))}

      {painel.metas?.bloqueado && (
        <Cartao style={{ borderWidth: 1, borderColor: tema.alerta }}>
          <Texto forte style={{ color: tema.alerta }}>App bloqueado</Texto>
          <Texto suave>Sua pontuação de aceitação está abaixo de 70 pontos.</Texto>
        </Cartao>
      )}

      {painel.gpsNegado && (
        <Cartao style={{ borderWidth: 1, borderColor: tema.alerta }}>
          <Texto forte style={{ color: tema.alerta }}>Localização desligada</Texto>
          <Texto suave>Permita a localização do VIEX nos ajustes do celular para receber corridas perto de você.</Texto>
        </Cartao>
      )}

      {painel.carregando && <CartaoEsqueleto linhas={2} />}
      {painel.oferta && <CartaoOferta oferta={painel.oferta} posicao={painel.posicao} onAceitar={painel.aceitar} onRecusar={painel.recusar} />}
      {painel.atual && <CartaoCorridaAtual corrida={painel.atual} posicao={painel.posicao} onCancelar={painel.cancelar} onIniciar={painel.iniciar} onFinalizar={finalizarEReceber} />}
      {!painel.carregando && !painel.oferta && !painel.atual && <MapaPosicao posicao={painel.posicao ?? CAMPO_MOURAO} altura={240} />}
      {!painel.carregando && !painel.oferta && !painel.atual && (
        <Texto suave style={{ textAlign: 'center' }}>
          {painel.online ? 'Procurando corridas perto de você.' : 'Você está offline e não recebe chamadas.'}
        </Texto>
      )}
      <View style={{ flexDirection: 'row', justifyContent: 'center', gap: 18 }}>
        <Pressable accessibilityRole="button" onPress={() => router.push('/cadastro')} style={{ padding: 6 }}>
          <Texto suave tamanho={13}>Meu cadastro</Texto>
        </Pressable>
        <Pressable accessibilityRole="button" onPress={painel.sair} style={{ padding: 6 }}>
          <Texto suave tamanho={13}>Sair da conta</Texto>
        </Pressable>
      </View>

      <View style={{ flex: 1 }} />
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <Cartao style={{ flex: 1, gap: 4 }}>
          <Rotulo cor={tema.textoSuave}>Créditos</Rotulo>
          {painel.metas ? <Surgir><Titulo tamanho={20}>{reais(painel.metas.saldoCreditos)}</Titulo></Surgir> : <Esqueleto largura="70%" altura={22} />}
        </Cartao>
        <Cartao style={{ flex: 1, gap: 4 }}>
          <Rotulo cor={tema.textoSuave}>Pontuação</Rotulo>
          {painel.metas ? <Surgir><Titulo tamanho={20}>{`${painel.metas.pontuacao} / 100`}</Titulo></Surgir> : <Esqueleto largura="70%" altura={22} />}
        </Cartao>
      </View>
      <Erro mensagem={painel.erro} />
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <View style={{ flex: 1 }}><Botao titulo="Carteira" variante="contorno" onPress={() => router.push('/carteira')} /></View>
        <View style={{ flex: 1 }}>
          <Botao titulo={painel.online ? 'Ficar offline' : 'Ficar online'} onPress={painel.alternarOnline} desabilitado={!painel.pronto || !!painel.oferta || !!painel.atual} />
        </View>
      </View>
    </Tela>
  );
}
