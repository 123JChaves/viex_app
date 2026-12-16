import { useState } from 'react';
import { View } from 'react-native';
import QRCode from 'react-native-qrcode-svg';
import * as Clipboard from 'expo-clipboard';

import { Botao, Texto } from './componentes';
import { useTema } from './tema';

/**
 * QR code do Pix + botão de copiar o "Pix Copia e Cola".
 * O QR fica sempre em fundo branco para qualquer banco conseguir ler.
 */
export function QrPix({ codigo, tamanho = 200 }: { codigo: string; tamanho?: number }) {
  const tema = useTema();
  const [copiado, setCopiado] = useState(false);
  return (
    <View style={{ alignItems: 'center', gap: 12 }}>
      <View style={{ padding: 14, borderRadius: 16, backgroundColor: '#FFFFFF', borderWidth: 1, borderColor: tema.borda }}>
        <QRCode value={codigo} size={tamanho} color="#001B38" backgroundColor="#FFFFFF" ecl="M" />
      </View>
      <Texto suave tamanho={11} style={{ textAlign: 'center' }} >{codigo.slice(0, 48)}…</Texto>
      <View style={{ alignSelf: 'stretch' }}>
        <Botao
          titulo={copiado ? 'Código copiado' : 'Copiar Pix Copia e Cola'}
          variante="contorno"
          onPress={async () => {
            await Clipboard.setStringAsync(codigo);
            setCopiado(true);
            setTimeout(() => setCopiado(false), 2500);
          }}
        />
      </View>
    </View>
  );
}
