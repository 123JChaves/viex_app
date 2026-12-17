import { Modal, Pressable, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Cartao, Texto, Titulo, useTema } from '@viex/ui';

import { coresDoIcone } from './IconePendencias';

export type Aviso = { titulo: string; texto: string; alerta?: boolean; acao?: { titulo: string; onPress: () => void } };

/** Sino da barra de cima; o ponto vermelho aparece quando há aviso. */
export function Sino({ quantos, onPress }: { quantos: number; onPress: () => void }) {
  const tema = useTema();
  const cores = coresDoIcone(tema);
  return (
    <Pressable accessibilityRole="button" accessibilityLabel={quantos ? `Notificações, ${quantos} novas` : 'Notificações'} onPress={onPress}
      style={{ width: 44, height: 44, borderRadius: 22, alignItems: 'center', justifyContent: 'center', backgroundColor: cores.fundo, borderWidth: 1, borderColor: cores.borda }}>
      <Svg width={22} height={22} viewBox="0 0 24 24" fill="none" stroke={cores.traco} strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round">
        <Path d="M6 8a6 6 0 1 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
        <Path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
      </Svg>
      {quantos > 0 && (
        <View style={{ position: 'absolute', top: 7, right: 8, width: 10, height: 10, borderRadius: 5, backgroundColor: '#E5484D', borderWidth: 1.5, borderColor: tema.fundo }} />
      )}
    </Pressable>
  );
}

/** Lista de avisos (cadastro, bloqueio, GPS...). As notificações push entram aqui depois. */
export function Notificacoes({ aberto, aoFechar, avisos }: { aberto: boolean; aoFechar: () => void; avisos: Aviso[] }) {
  const tema = useTema();
  return (
    <Modal visible={aberto} transparent animationType="fade" onRequestClose={aoFechar}>
      <Pressable accessibilityLabel="Fechar notificações" onPress={aoFechar} style={{ flex: 1, backgroundColor: 'rgba(0,0,0,0.45)' }}>
        <SafeAreaView>
          <Pressable onPress={() => {}} style={{ margin: 14, padding: 18, borderRadius: 18, backgroundColor: tema.fundo, gap: 12 }}>
            <Titulo tamanho={18}>Notificações</Titulo>
            {avisos.length === 0 && <Texto suave>Nenhuma notificação por enquanto.</Texto>}
            {avisos.map((aviso) => (
              <Cartao key={aviso.titulo} style={{ gap: 4, borderWidth: 1, borderColor: aviso.alerta ? tema.alerta : tema.dourado }}>
                <Texto forte style={{ color: aviso.alerta ? tema.alerta : tema.dourado }}>{aviso.titulo}</Texto>
                <Texto suave>{aviso.texto}</Texto>
                {aviso.acao && (
                  <Pressable accessibilityRole="button" onPress={() => { aoFechar(); aviso.acao?.onPress(); }} style={{ paddingTop: 6 }}>
                    <Texto forte style={{ color: tema.dourado }}>{aviso.acao.titulo} ›</Texto>
                  </Pressable>
                )}
              </Cartao>
            ))}
          </Pressable>
        </SafeAreaView>
      </Pressable>
    </Modal>
  );
}
