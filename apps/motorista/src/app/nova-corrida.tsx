import { useMemo } from 'react';
import { ActivityIndicator, Pressable, ScrollView, View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';
import { CAMPO_MOURAO, FORMAS_DA_RUA, MAX_PASSAGEIROS, nomeFormaPagamento, type FormaPagamento, type SugestaoEndereco } from '@viex/dominio';
import { Botao, Cabecalho, Campo, Cartao, Erro, Opcoes, Rotulo, Tela, Texto, useTema } from '@viex/ui';

import { useBuscarEndereco } from '../casos/useBuscarEndereco';
import { useNovaCorrida, type Escolhendo, type Local } from '../casos/useNovaCorrida';

const PASSAGEIROS = Array.from({ length: MAX_PASSAGEIROS }, (_, indice) => ({ valor: String(indice + 1), rotulo: String(indice + 1) }));
const FORMAS = FORMAS_DA_RUA.map((forma) => ({ valor: forma as FormaPagamento, rotulo: nomeFormaPagamento[forma] }));

/** Tela "ligar a bandeira": o motorista abre a corrida com o passageiro no carro. */
export default function NovaCorrida() {
  const tema = useTema();
  const params = useLocalSearchParams<{ lat?: string; lng?: string }>();
  const posicao = useMemo(() => {
    const lat = Number(params.lat);
    const lng = Number(params.lng);
    return params.lat && params.lng && Number.isFinite(lat) && Number.isFinite(lng) ? { lat, lng } : CAMPO_MOURAO;
  }, [params.lat, params.lng]);
  const nova = useNovaCorrida(posicao);

  async function ligar() {
    const corrida = await nova.abrir();
    if (corrida) router.back();
  }

  if (nova.escolhendo !== null) {
    return <EscolherEndereco perto={posicao} titulo={tituloDe(nova.escolhendo)} aoEscolher={nova.escolher} aoVoltar={() => nova.setEscolhendo(null)} />;
  }

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Abrir corrida" />
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ gap: 14, paddingBottom: 28 }}>
        <Cartao>
          <Rotulo>Trajeto</Rotulo>
          <PontoDoTrajeto cor="#0C3260" titulo="Origem" local={nova.origem} onPress={() => nova.setEscolhendo('origem')} />
          {nova.paradas.map((parada, indice) => (
            <PontoDoTrajeto key={`parada-${indice}`} cor="#5B6B82" titulo={`Parada ${indice + 1}`} local={parada}
              onPress={() => nova.setEscolhendo(indice)} onRemover={() => nova.removerParada(indice)} />
          ))}
          <PontoDoTrajeto cor="#A18A54" titulo="Destino" local={nova.destino} vazio="Toque para escolher o destino" onPress={() => nova.setEscolhendo('destino')} />
          {nova.podeAdicionarParada ? (
            <Pressable accessibilityRole="button" onPress={() => nova.setEscolhendo(nova.paradas.length)} hitSlop={6} style={{ paddingVertical: 8 }}>
              <Texto forte style={{ color: tema.dourado }}>+ Adicionar parada</Texto>
            </Pressable>
          ) : (
            <Texto suave tamanho={12}>Até 3 paradas por corrida.</Texto>
          )}
        </Cartao>

        <Cartao>
          <Rotulo>Passageiros no carro</Rotulo>
          <Opcoes opcoes={PASSAGEIROS} valor={String(nova.passageiros)} onChange={(valor) => nova.setPassageiros(Number(valor))} />
          <Texto suave tamanho={12}>Lotação máxima: 4 passageiros.</Texto>
        </Cartao>

        <Cartao>
          <Rotulo>Como o passageiro paga</Rotulo>
          <Opcoes opcoes={FORMAS} valor={nova.forma} onChange={nova.setForma} />
        </Cartao>

        <Erro mensagem={nova.erro} />
        <Botao titulo="Ligar o taxímetro" onPress={ligar} carregando={nova.abrindo} desabilitado={!nova.podeAbrir} />
        {!nova.destino && <Texto suave tamanho={12}>Escolha o destino para começar.</Texto>}
      </ScrollView>
    </Tela>
  );
}

function tituloDe(escolhendo: Exclude<Escolhendo, null>) {
  if (escolhendo === 'origem') return 'De onde sai a corrida?';
  if (escolhendo === 'destino') return 'Para onde vamos?';
  return `Parada ${escolhendo + 1}`;
}

function PontoDoTrajeto({ cor, titulo, local, vazio, onPress, onRemover }: {
  cor: string;
  titulo: string;
  local: Local | null;
  vazio?: string;
  onPress: () => void;
  onRemover?: () => void;
}) {
  const tema = useTema();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
      <View style={{ width: 12, height: 12, borderRadius: 6, backgroundColor: cor }} />
      <Pressable accessibilityRole="button" accessibilityLabel={`Trocar ${titulo.toLowerCase()}`} onPress={onPress}
        style={({ pressed }) => ({ flex: 1, paddingVertical: 8, opacity: pressed ? 0.6 : 1 })}>
        <Texto suave tamanho={12}>{titulo}</Texto>
        <Texto forte={!!local}>{local?.texto ?? vazio ?? ''}</Texto>
      </Pressable>
      {onRemover && (
        <Pressable accessibilityRole="button" accessibilityLabel={`Tirar ${titulo.toLowerCase()}`} onPress={onRemover} hitSlop={10}>
          <Texto forte style={{ color: tema.alerta }}>Tirar</Texto>
        </Pressable>
      )}
    </View>
  );
}

function EscolherEndereco({ perto, titulo, aoEscolher, aoVoltar }: {
  perto: { lat: number; lng: number };
  titulo: string;
  aoEscolher: (endereco: { texto: string; ponto: { lat: number; lng: number } }) => void;
  aoVoltar: () => void;
}) {
  const tema = useTema();
  const busca = useBuscarEndereco(perto);

  async function escolher(sugestao: SugestaoEndereco) {
    const endereco = await busca.escolher(sugestao);
    if (endereco) aoEscolher(endereco);
  }

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Texto forte tamanho={20}>{titulo}</Texto>
      <Campo rotulo="Endereço" valor={busca.texto} onChange={busca.setTexto} placeholder="Rua, número ou lugar" maiusculas="words" />
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ paddingBottom: 20 }}>
        {busca.poucasLetras && <Texto suave>Digite pelo menos 3 letras.</Texto>}
        {busca.buscando && <ActivityIndicator color={tema.dourado} style={{ marginVertical: 12 }} />}
        {busca.sugestoes.map((sugestao) => (
          <Pressable key={sugestao.id} accessibilityRole="button" disabled={busca.escolhendo} onPress={() => escolher(sugestao)}
            style={({ pressed }) => ({ paddingVertical: 14, borderBottomWidth: 1, borderColor: tema.borda, opacity: pressed ? 0.6 : 1 })}>
            <Texto forte>{sugestao.principal}</Texto>
            {!!sugestao.secundario && <Texto suave tamanho={12}>{sugestao.secundario}</Texto>}
          </Pressable>
        ))}
        {!busca.buscando && !busca.poucasLetras && busca.texto.trim().length >= 3 && busca.sugestoes.length === 0 && !busca.erro && (
          <Texto suave>Nenhum endereço encontrado.</Texto>
        )}
        <View style={{ marginTop: 8, gap: 10 }}>
          <Erro mensagem={busca.erro} />
          <Botao titulo="Voltar" variante="contorno" onPress={aoVoltar} />
        </View>
      </ScrollView>
    </Tela>
  );
}
