import { ActivityIndicator, Pressable, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import type { SugestaoEndereco } from '@viex/dominio';
import { Cabecalho, Campo, Erro, Tela, Texto, useTema } from '@viex/ui';

import { useBuscarEndereco } from '../casos/useBuscarEndereco';
import { useMinhaLocalizacao } from '../casos/useMinhaLocalizacao';

export default function BuscarDestino() {
  const tema = useTema();
  const { local } = useMinhaLocalizacao();
  const busca = useBuscarEndereco(local.ponto);

  async function escolher(sugestao: SugestaoEndereco) {
    const endereco = await busca.escolher(sugestao);
    if (!endereco) return;
    router.push({
      pathname: '/categoria',
      params: {
        origemLat: String(local.ponto.lat), origemLng: String(local.ponto.lng), origemTexto: local.texto,
        destinoLat: String(endereco.ponto.lat), destinoLng: String(endereco.ponto.lng), destinoTexto: endereco.texto,
      },
    });
  }

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Para onde vamos?" />
      <Texto suave>Embarque: {local.texto}</Texto>
      <Campo rotulo="Destino" valor={busca.texto} onChange={busca.setTexto} placeholder="Rua, número ou lugar" maiusculas="words" />
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ paddingBottom: 20 }}>
        {busca.poucasLetras && <Texto suave>Digite pelo menos 3 letras.</Texto>}
        {busca.buscando && <ActivityIndicator color={tema.dourado} style={{ marginVertical: 12 }} />}
        {busca.sugestoes.map((sugestao) => (
          <Pressable
            key={sugestao.id}
            accessibilityRole="button"
            disabled={busca.escolhendo}
            onPress={() => escolher(sugestao)}
            style={({ pressed }) => ({ paddingVertical: 14, borderBottomWidth: 1, borderColor: tema.borda, opacity: pressed ? 0.6 : 1 })}
          >
            <Texto forte>{sugestao.principal}</Texto>
            {!!sugestao.secundario && <Texto suave tamanho={12}>{sugestao.secundario}</Texto>}
          </Pressable>
        ))}
        {!busca.buscando && !busca.poucasLetras && busca.texto.trim().length >= 3 && busca.sugestoes.length === 0 && !busca.erro && (
          <Texto suave>Nenhum endereço encontrado.</Texto>
        )}
        <View style={{ marginTop: 8 }}><Erro mensagem={busca.erro} /></View>
      </ScrollView>
    </Tela>
  );
}
