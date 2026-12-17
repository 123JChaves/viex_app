import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Animated, Easing, Image, Modal, Pressable, View } from 'react-native';
import { router } from 'expo-router';
import * as ImagePicker from 'expo-image-picker';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { motoristas } from '@viex/api';
import type { Motorista } from '@viex/dominio';
import { Erro, Texto, Titulo, useTema } from '@viex/ui';

const ALTURA_FORA = 600; // de onde a tela desce (acima do topo)

/** Tela que desce do topo ao tocar na marca VIEX: foto do motorista e os atalhos. */
export function MenuLateral({ aberto, aoFechar, aoSair, motorista, aoTrocarFoto }: {
  aberto: boolean;
  aoFechar: () => void;
  aoSair: () => void;
  motorista: Motorista | null;
  aoTrocarFoto: (atualizado: Motorista) => void;
}) {
  const tema = useTema();
  const margens = useSafeAreaInsets();
  const descida = useRef(new Animated.Value(-ALTURA_FORA)).current;
  const [visivel, setVisivel] = useState(false);

  useEffect(() => {
    if (aberto) {
      setVisivel(true);
      Animated.timing(descida, { toValue: 0, duration: 280, easing: Easing.out(Easing.cubic), useNativeDriver: true }).start();
    } else if (visivel) {
      Animated.timing(descida, { toValue: -ALTURA_FORA, duration: 220, easing: Easing.in(Easing.cubic), useNativeDriver: true }).start(() => setVisivel(false));
    }
  }, [aberto, descida, visivel]);

  const ir = (destino: '/cadastro' | '/carteira' | '/extrato' | '/configuracoes') => {
    aoFechar();
    router.push(destino);
  };
  const fundo = descida.interpolate({ inputRange: [-ALTURA_FORA, 0], outputRange: [0, 1] });

  return (
    <Modal visible={visivel} transparent animationType="none" onRequestClose={aoFechar} statusBarTranslucent>
      <Animated.View style={{ position: 'absolute', top: 0, bottom: 0, left: 0, right: 0, backgroundColor: 'rgba(0,0,0,0.45)', opacity: fundo }}>
        <Pressable accessibilityLabel="Fechar menu" onPress={aoFechar} style={{ flex: 1 }} />
      </Animated.View>
      <Animated.View style={{
        transform: [{ translateY: descida }], backgroundColor: tema.fundo, paddingTop: margens.top + 16, paddingHorizontal: 22, paddingBottom: 14,
        borderBottomLeftRadius: 24, borderBottomRightRadius: 24, gap: 6,
        shadowColor: '#000', shadowOpacity: 0.3, shadowRadius: 16, shadowOffset: { width: 0, height: 8 }, elevation: 12,
      }}>
        {motorista && <Perfil motorista={motorista} aoTrocarFoto={aoTrocarFoto} />}
        <View style={{ height: 1, backgroundColor: tema.borda, marginVertical: 8 }} />
        <ItemMenu texto="Carteira e metas" onPress={() => ir('/carteira')} />
        <ItemMenu texto="Extrato de ganhos" onPress={() => ir('/extrato')} />
        <ItemMenu texto="Meu cadastro" onPress={() => ir('/cadastro')} />
        <ItemMenu texto="Configurações" onPress={() => ir('/configuracoes')} />
        <ItemMenu texto="Sair da conta" suave onPress={() => { aoFechar(); aoSair(); }} />
        <Pressable accessibilityLabel="Fechar menu" onPress={aoFechar} style={{ alignSelf: 'center', paddingTop: 8, paddingHorizontal: 30 }}>
          <View style={{ width: 44, height: 5, borderRadius: 3, backgroundColor: tema.borda }} />
        </Pressable>
      </Animated.View>
    </Modal>
  );
}

/** Foto do motorista (ou as iniciais) com o nome; tocar na foto troca. */
function Perfil({ motorista, aoTrocarFoto }: { motorista: Motorista; aoTrocarFoto: (atualizado: Motorista) => void }) {
  const tema = useTema();
  const [versao, setVersao] = useState(0);
  const [enviando, setEnviando] = useState(false);
  const [erro, setErro] = useState<string | null>(null);
  const iniciais = motorista.nome.split(' ').filter(Boolean).slice(0, 2).map((parte) => parte[0]).join('').toUpperCase();

  async function trocarFoto() {
    setErro(null);
    const permissao = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permissao.granted) return setErro('Permita o acesso às fotos nos ajustes do celular.');
    const escolha = await ImagePicker.launchImageLibraryAsync({ mediaTypes: ['images'], allowsEditing: true, aspect: [1, 1], quality: 0.6 });
    if (escolha.canceled || !escolha.assets[0]) return;
    setEnviando(true);
    try {
      const imagem = await (await fetch(escolha.assets[0].uri)).blob();
      aoTrocarFoto(await motoristas.enviarFoto(motorista.id, 'perfil', imagem));
      setVersao(Date.now());
    } catch (falha) {
      setErro((falha as Error).message);
    } finally {
      setEnviando(false);
    }
  }

  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 16 }}>
      <Pressable accessibilityRole="button" accessibilityLabel="Trocar foto" onPress={trocarFoto}
        style={{ width: 72, height: 72, borderRadius: 36, overflow: 'hidden', backgroundColor: tema.superficie, borderWidth: 2, borderColor: tema.dourado, alignItems: 'center', justifyContent: 'center' }}>
        {enviando ? <ActivityIndicator color={tema.dourado} />
          : motorista.cadastro.temFotoPerfil ? <Image source={motoristas.fotoPerfil(motorista.id, versao)} style={{ width: '100%', height: '100%' }} />
          : <Titulo tamanho={24} style={{ color: tema.dourado }}>{iniciais}</Titulo>}
      </Pressable>
      <View style={{ flex: 1, gap: 2 }}>
        <Titulo tamanho={19}>{motorista.nome}</Titulo>
        <Pressable onPress={trocarFoto} hitSlop={6}>
          <Texto tamanho={13} style={{ color: tema.dourado }}>{motorista.cadastro.temFotoPerfil ? 'Trocar foto' : 'Colocar foto'}</Texto>
        </Pressable>
        <Erro mensagem={erro} />
      </View>
    </View>
  );
}

function ItemMenu({ texto, onPress, suave }: { texto: string; onPress: () => void; suave?: boolean }) {
  return (
    <Pressable accessibilityRole="menuitem" onPress={onPress} style={{ paddingVertical: 12 }}>
      <Texto forte={!suave} suave={suave} tamanho={16}>{texto}</Texto>
    </Pressable>
  );
}
