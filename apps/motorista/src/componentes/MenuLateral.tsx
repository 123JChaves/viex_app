import { Modal, Pressable, View } from 'react-native';
import { router } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Texto, useTema } from '@viex/ui';

/** Caixa que cai logo abaixo da marca VIEX com os atalhos do motorista. */
export function MenuLateral({ aberto, aoFechar, aoSair }: { aberto: boolean; aoFechar: () => void; aoSair: () => void }) {
  const tema = useTema();
  const margens = useSafeAreaInsets();
  const ir = (destino: '/cadastro' | '/carteira' | '/extrato') => {
    aoFechar();
    router.push(destino);
  };
  return (
    <Modal visible={aberto} transparent animationType="fade" onRequestClose={aoFechar}>
      <Pressable accessibilityLabel="Fechar menu" onPress={aoFechar} style={{ flex: 1, backgroundColor: 'rgba(0,0,0,0.25)' }}>
        <Pressable onPress={() => {}} style={{
          position: 'absolute', top: margens.top + 52, left: 14, minWidth: 220, borderRadius: 14, paddingVertical: 6,
          backgroundColor: tema.fundo, borderWidth: 1, borderColor: tema.borda,
          shadowColor: '#000', shadowOpacity: 0.25, shadowRadius: 12, shadowOffset: { width: 0, height: 6 }, elevation: 8,
        }}>
          <ItemMenu texto="Carteira e metas" onPress={() => ir('/carteira')} />
          <ItemMenu texto="Extrato de ganhos" onPress={() => ir('/extrato')} />
          <ItemMenu texto="Meu cadastro" onPress={() => ir('/cadastro')} />
          <View style={{ height: 1, backgroundColor: tema.borda, marginVertical: 4 }} />
          <ItemMenu texto="Sair da conta" suave onPress={() => { aoFechar(); aoSair(); }} />
        </Pressable>
      </Pressable>
    </Modal>
  );
}

function ItemMenu({ texto, onPress, suave }: { texto: string; onPress: () => void; suave?: boolean }) {
  return (
    <Pressable accessibilityRole="menuitem" onPress={onPress} style={{ paddingVertical: 12, paddingHorizontal: 18 }}>
      <Texto forte={!suave} suave={suave} tamanho={15}>{texto}</Texto>
    </Pressable>
  );
}
