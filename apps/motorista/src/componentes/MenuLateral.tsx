import { Modal, Pressable, View } from 'react-native';
import { router } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { nomeCategoria, reais, type Metas, type Motorista } from '@viex/dominio';
import { Marca, Rotulo, Texto, Titulo, useTema } from '@viex/ui';

/** Barra lateral que abre ao tocar na marca VIEX: dados do motorista e atalhos. */
export function MenuLateral({ aberto, aoFechar, motorista, metas, aoSair }: {
  aberto: boolean;
  aoFechar: () => void;
  motorista: Motorista | null;
  metas: Metas | null;
  aoSair: () => void;
}) {
  const tema = useTema();
  const ir = (destino: '/cadastro' | '/carteira' | '/extrato') => {
    aoFechar();
    router.push(destino);
  };
  return (
    <Modal visible={aberto} transparent animationType="fade" onRequestClose={aoFechar}>
      <View style={{ flex: 1, flexDirection: 'row' }}>
        <SafeAreaView style={{ width: '78%', maxWidth: 340, backgroundColor: tema.fundo }}>
          <View style={{ flex: 1, padding: 22, gap: 18 }}>
            <Marca altura={30} />
            <View style={{ gap: 2 }}>
              <Titulo tamanho={20}>{motorista?.nome ?? ''}</Titulo>
              {motorista && <Texto style={{ color: tema.dourado }}>{nomeCategoria(motorista.categoria)}</Texto>}
            </View>
            <View style={{ flexDirection: 'row', gap: 22 }}>
              <View>
                <Rotulo cor={tema.textoSuave}>Créditos</Rotulo>
                <Texto forte>{metas ? reais(metas.saldoCreditos) : '…'}</Texto>
              </View>
              <View>
                <Rotulo cor={tema.textoSuave}>Pontuação</Rotulo>
                <Texto forte>{metas ? `${metas.pontuacao} / 100` : '…'}</Texto>
              </View>
            </View>
            <View style={{ height: 1, backgroundColor: tema.borda }} />
            <ItemMenu texto="Carteira e metas" onPress={() => ir('/carteira')} />
            <ItemMenu texto="Extrato de ganhos" onPress={() => ir('/extrato')} />
            <ItemMenu texto="Meu cadastro" onPress={() => ir('/cadastro')} />
            <View style={{ flex: 1 }} />
            <ItemMenu texto="Sair da conta" suave onPress={() => { aoFechar(); aoSair(); }} />
          </View>
        </SafeAreaView>
        <Pressable accessibilityLabel="Fechar menu" onPress={aoFechar} style={{ flex: 1, backgroundColor: 'rgba(0,0,0,0.45)' }} />
      </View>
    </Modal>
  );
}

function ItemMenu({ texto, onPress, suave }: { texto: string; onPress: () => void; suave?: boolean }) {
  return (
    <Pressable accessibilityRole="button" onPress={onPress} style={{ paddingVertical: 8 }}>
      <Texto forte={!suave} suave={suave} tamanho={16}>{texto}</Texto>
    </Pressable>
  );
}
