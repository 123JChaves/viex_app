import { Pressable, View } from 'react-native';
import { router } from 'expo-router';
import { nomeCategoria, reais } from '@viex/dominio';
import { Botao, Cartao, CartaoEsqueleto, Erro, Esqueleto, Marca, Rotulo, Surgir, Tela, Texto, Titulo, useTema } from '@viex/ui';

import { usePainel } from '../casos/usePainel';
import { CartaoCorridaAtual, CartaoOferta } from '../componentes/CartoesDeCorrida';

export default function MotoristaInicio() {
  const t = useTema();
  const p = usePainel();

  async function finalizarEReceber() {
    const id = await p.finalizar();
    if (id) router.push({ pathname: '/cobrar/[id]', params: { id } });
  }

  return (
    <Tela>
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
          <Marca altura={26} />
          <Rotulo cor={t.textoSuave}>Motorista</Rotulo>
        </View>
        {p.motorista ? <Texto forte style={{ color: t.dourado }}>{nomeCategoria(p.motorista.categoria)}</Texto> : <Esqueleto largura={70} altura={16} />}
      </View>

      {p.motorista && !p.motorista.aprovado && (
        <Cartao style={{ borderWidth: 1, borderColor: t.dourado, gap: 4 }}>
          <Texto forte style={{ color: t.dourado }}>Cadastro em análise</Texto>
          <Texto suave>Olá, {p.motorista.nome.split(' ')[0]}! A VIEX está conferindo seus dados. Assim que aprovar, você já pode ficar online.</Texto>
        </Cartao>
      )}

      {p.metas?.bloqueado && (
        <Cartao style={{ borderWidth: 1, borderColor: t.alerta }}>
          <Texto forte style={{ color: t.alerta }}>App bloqueado</Texto>
          <Texto suave>Sua pontuação de aceitação está abaixo de 70 pontos.</Texto>
        </Cartao>
      )}

      {p.carregando && <CartaoEsqueleto linhas={2} />}
      {p.oferta && <CartaoOferta oferta={p.oferta} onAceitar={p.aceitar} onRecusar={p.recusar} />}
      {p.atual && <CartaoCorridaAtual corrida={p.atual} onCancelar={p.cancelar} onIniciar={p.iniciar} onFinalizar={finalizarEReceber} />}
      {!p.carregando && !p.oferta && !p.atual && (
        <Texto suave style={{ textAlign: 'center' }}>
          {p.online ? 'Procurando corridas perto de você.' : 'Você está offline e não recebe chamadas.'}
        </Texto>
      )}
      <Pressable accessibilityRole="button" onPress={p.sair} style={{ alignSelf: 'center', padding: 6 }}>
        <Texto suave tamanho={13}>Sair da conta</Texto>
      </Pressable>

      <View style={{ flex: 1 }} />
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <Cartao style={{ flex: 1, gap: 4 }}>
          <Rotulo cor={t.textoSuave}>Créditos</Rotulo>
          {p.metas ? <Surgir><Titulo tamanho={20}>{reais(p.metas.saldoCreditos)}</Titulo></Surgir> : <Esqueleto largura="70%" altura={22} />}
        </Cartao>
        <Cartao style={{ flex: 1, gap: 4 }}>
          <Rotulo cor={t.textoSuave}>Pontuação</Rotulo>
          {p.metas ? <Surgir><Titulo tamanho={20}>{`${p.metas.pontuacao} / 100`}</Titulo></Surgir> : <Esqueleto largura="70%" altura={22} />}
        </Cartao>
      </View>
      <Erro mensagem={p.erro} />
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <View style={{ flex: 1 }}><Botao titulo="Carteira" variante="contorno" onPress={() => router.push('/carteira')} /></View>
        <View style={{ flex: 1 }}>
          <Botao titulo={p.online ? 'Ficar offline' : 'Ficar online'} onPress={p.alternarOnline} desabilitado={!p.pronto || !!p.oferta || !!p.atual} />
        </View>
      </View>
    </Tela>
  );
}
