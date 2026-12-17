import { useEffect, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { FORMAS_DA_RUA, MAX_PASSAGEIROS, nomeFormaPagamento, type FormaPagamento, type Ponto, type SugestaoEndereco } from '@viex/dominio';
import { Botao, Cabecalho, Campo, Cartao, Erro, Opcoes, Rotulo, Tela, Texto, useTema } from '@viex/ui';

import { useBuscarEndereco } from '../casos/useBuscarEndereco';
import { useNovaCorrida, type Local } from '../casos/useNovaCorrida';

const PASSAGEIROS = Array.from({ length: MAX_PASSAGEIROS }, (_, indice) => ({ valor: String(indice + 1), rotulo: String(indice + 1) }));
const FORMAS = FORMAS_DA_RUA.map((forma) => ({ valor: forma as FormaPagamento, rotulo: nomeFormaPagamento[forma] }));

/** Tela "abrir a maçaneta": o motorista abre a corrida com o passageiro no carro. */
export default function NovaCorrida() {
  const tema = useTema();
  const nova = useNovaCorrida();

  async function ligar() {
    const corrida = await nova.abrir();
    if (corrida) router.back();
  }

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Abrir maçaneta" />
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ gap: 14, paddingBottom: 28 }}>
        <Cartao>
          <CampoDeEndereco rotulo={nova.usandoGps ? 'Origem (pelo GPS do celular)' : 'Origem'} local={nova.origem} perto={nova.origem.ponto}
            aoEscolher={(local) => local && nova.trocarOrigem(local)} />
          {nova.enderecos.map((local, indice) => (
            <CampoDeEndereco key={`endereco-${indice}`} rotulo={indice === 0 ? 'Destino' : `Endereço adicional ${indice}`}
              local={local} perto={nova.origem.ponto} placeholder="Digite o endereço"
              aoEscolher={(escolhido) => nova.definirEndereco(indice, escolhido)}
              aoRemover={indice > 0 ? () => nova.remover(indice) : undefined} />
          ))}
          {nova.podeAdicionar && (
            <Pressable accessibilityRole="button" onPress={nova.adicionar} hitSlop={6} style={{ paddingVertical: 6 }}>
              <Texto forte style={{ color: tema.dourado }}>+ Adicionar endereço</Texto>
            </Pressable>
          )}
          {nova.enderecos.length > 1 && <Texto suave tamanho={12}>A corrida passa pelos endereços na ordem da tela.</Texto>}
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
        {!nova.podeAbrir && !nova.abrindo && <Texto suave tamanho={12}>Digite o destino para começar.</Texto>}
      </ScrollView>
    </Tela>
  );
}

/**
 * Campo de endereço com as sugestões logo abaixo. Ao escolher uma sugestão,
 * o campo mostra o endereço completo; mudar o texto desfaz a escolha.
 */
function CampoDeEndereco({ rotulo, local, perto, placeholder, aoEscolher, aoRemover }: {
  rotulo: string;
  local: Local | null;
  perto: Ponto;
  placeholder?: string;
  aoEscolher: (local: Local | null) => void;
  aoRemover?: () => void;
}) {
  const tema = useTema();
  const busca = useBuscarEndereco(perto);
  const [digitando, setDigitando] = useState(false);

  // Quando o endereço muda por fora (o GPS achou a origem), o campo mostra ele.
  useEffect(() => {
    if (!digitando) busca.setTexto(local?.texto ?? '');
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [local?.texto]);

  function mudarTexto(texto: string) {
    setDigitando(true);
    busca.setTexto(texto);
    if (local) aoEscolher(null);
  }

  async function escolher(sugestao: SugestaoEndereco) {
    const endereco = await busca.escolher(sugestao);
    if (!endereco) return;
    setDigitando(false);
    busca.setTexto(endereco.texto);
    aoEscolher(endereco);
  }

  return (
    <View style={{ gap: 6 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <Texto suave tamanho={12}>{rotulo}</Texto>
        {aoRemover && (
          <Pressable accessibilityRole="button" accessibilityLabel={`Tirar ${rotulo.toLowerCase()}`} onPress={aoRemover} hitSlop={10}>
            <Texto forte tamanho={12} style={{ color: tema.alerta }}>Tirar</Texto>
          </Pressable>
        )}
      </View>
      <Campo rotulo={rotulo} valor={busca.texto} onChange={mudarTexto} placeholder={placeholder} maiusculas="words" />
      {digitando && (
        <View>
          {busca.poucasLetras && <Texto suave tamanho={12}>Digite pelo menos 3 letras.</Texto>}
          {busca.buscando && <ActivityIndicator color={tema.dourado} style={{ marginVertical: 8 }} />}
          {busca.sugestoes.map((sugestao) => (
            <Pressable key={sugestao.id} accessibilityRole="button" disabled={busca.escolhendo} onPress={() => escolher(sugestao)}
              style={({ pressed }) => ({ paddingVertical: 12, borderBottomWidth: 1, borderColor: tema.borda, opacity: pressed ? 0.6 : 1 })}>
              <Texto forte>{sugestao.principal}</Texto>
              {!!sugestao.secundario && <Texto suave tamanho={12}>{sugestao.secundario}</Texto>}
            </Pressable>
          ))}
          {!busca.buscando && !busca.poucasLetras && busca.texto.trim().length >= 3 && busca.sugestoes.length === 0 && !busca.erro && (
            <Texto suave tamanho={12}>Nenhum endereço encontrado.</Texto>
          )}
          <Erro mensagem={busca.erro} />
        </View>
      )}
    </View>
  );
}
