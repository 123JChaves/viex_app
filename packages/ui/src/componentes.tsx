import { ReactNode } from 'react';
import { ActivityIndicator, Image, Pressable, StyleProp, StyleSheet, Text, TextInput, TextStyle, View, ViewStyle } from 'react-native';
import { router } from 'expo-router';
import Svg, { Path } from 'react-native-svg';
import { SafeAreaView } from 'react-native-safe-area-context';

import { fontes, useTema } from './tema';

export function Tela({ children, style }: { children: ReactNode; style?: StyleProp<ViewStyle> }) {
  const tema = useTema();
  return (
    <SafeAreaView style={[{ flex: 1, backgroundColor: tema.fundo }]}>
      <View style={[{ flex: 1, padding: 20, gap: 14 }, style]}>{children}</View>
    </SafeAreaView>
  );
}

export function Marca({ altura = 28 }: { altura?: number }) {
  const tema = useTema();
  return <Image source={tema.marca} accessibilityLabel="VIEX" style={{ height: altura, width: altura * (378 / 212) }} resizeMode="contain" />;
}

export function Cabecalho({ titulo }: { titulo: string }) {
  const tema = useTema();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Voltar"
        onPress={() => router.back()}
        style={{ width: 44, height: 44, borderRadius: 22, borderWidth: 1, borderColor: tema.borda, alignItems: 'center', justifyContent: 'center' }}
      >
        <Svg width={20} height={20} viewBox="0 0 24 24" fill="none" stroke={tema.dourado} strokeWidth={2}>
          <Path d="M15 5l-7 7 7 7" />
        </Svg>
      </Pressable>
      <Titulo tamanho={20}>{titulo}</Titulo>
    </View>
  );
}

export function Titulo({ children, tamanho = 26, style }: { children: ReactNode; tamanho?: number; style?: StyleProp<TextStyle> }) {
  const tema = useTema();
  return <Text style={[{ fontFamily: fontes.titulo, fontSize: tamanho, color: tema.texto, letterSpacing: -0.4 }, style]}>{children}</Text>;
}

export function Rotulo({ children, cor }: { children: ReactNode; cor?: string }) {
  const tema = useTema();
  return (
    <Text style={{ fontFamily: fontes.textoForte, fontSize: 11, letterSpacing: 2, textTransform: 'uppercase', color: cor ?? tema.dourado }}>
      {children}
    </Text>
  );
}

export function Texto({ children, suave, forte, tamanho = 14, style }: { children: ReactNode; suave?: boolean; forte?: boolean; tamanho?: number; style?: StyleProp<TextStyle> }) {
  const tema = useTema();
  return (
    <Text style={[{ fontFamily: forte ? fontes.textoForte : fontes.texto, fontSize: tamanho, color: suave ? tema.textoSuave : tema.texto }, style]}>
      {children}
    </Text>
  );
}

export function Cartao({ children, style, destaque }: { children: ReactNode; style?: StyleProp<ViewStyle>; destaque?: boolean }) {
  const tema = useTema();
  return (
    <View
      style={[
        { backgroundColor: destaque ? tema.destaque : tema.superficie, borderRadius: 16, padding: 14, gap: 8 },
        destaque && { borderWidth: 1, borderColor: tema.borda, borderRadius: 22, padding: 18 },
        style,
      ]}
    >
      {children}
    </View>
  );
}

export function Botao({ titulo, onPress, variante = 'principal', carregando, desabilitado }: {
  titulo: string;
  onPress: () => void;
  variante?: 'principal' | 'contorno' | 'perigo';
  carregando?: boolean;
  desabilitado?: boolean;
}) {
  const tema = useTema();
  const principal = variante === 'principal';
  const cor = variante === 'perigo' ? tema.alerta : principal ? tema.botaoTexto : tema.texto;
  return (
    <Pressable
      accessibilityRole="button"
      disabled={desabilitado || carregando}
      onPress={onPress}
      style={({ pressed }) => [
        estilos.botao,
        principal ? { backgroundColor: tema.botao } : { borderWidth: 1, borderColor: variante === 'perigo' ? tema.alerta : tema.borda },
        (pressed || desabilitado) && { opacity: 0.7 },
      ]}
    >
      {carregando ? <ActivityIndicator color={cor} /> : <Text style={{ fontFamily: fontes.textoNegrito, fontSize: 16, color: cor }}>{titulo}</Text>}
    </Pressable>
  );
}

export function Barra({ valor, marcador }: { valor: number; marcador?: number }) {
  const tema = useTema();
  return (
    <View style={{ height: 6, borderRadius: 3, backgroundColor: tema.trilho }}>
      <View style={{ width: `${Math.max(0, Math.min(100, valor))}%`, height: 6, borderRadius: 3, backgroundColor: tema.dourado }} />
      {marcador !== undefined && (
        <View style={{ position: 'absolute', left: `${marcador}%`, top: -3, width: 2, height: 12, backgroundColor: tema.alerta }} />
      )}
    </View>
  );
}

export function Linha({ rotulo, valor, cor }: { rotulo: string; valor: string; cor?: string }) {
  const tema = useTema();
  return (
    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
      <Texto suave>{rotulo}</Texto>
      <Text style={{ fontFamily: fontes.textoForte, fontSize: 14, color: cor ?? tema.texto }}>{valor}</Text>
    </View>
  );
}

export function Erro({ mensagem }: { mensagem: string | null }) {
  const tema = useTema();
  if (!mensagem) return null;
  return <Text style={{ fontFamily: fontes.textoMedio, fontSize: 13, color: tema.alerta }}>{mensagem}</Text>;
}

const estilos = StyleSheet.create({
  botao: { height: 56, borderRadius: 28, alignItems: 'center', justifyContent: 'center', paddingHorizontal: 20 },
});

export function Selo({ texto, tom = 'neutro' }: { texto: string; tom?: 'neutro' | 'dourado' | 'sucesso' | 'alerta' }) {
  const tema = useTema();
  const cor = tom === 'dourado' ? tema.dourado : tom === 'sucesso' ? tema.sucesso : tom === 'alerta' ? tema.alerta : tema.textoSuave;
  return (
    <View style={{ alignSelf: 'flex-start', borderWidth: 1, borderColor: cor, borderRadius: 10, paddingHorizontal: 8, paddingVertical: 3 }}>
      <Text style={{ fontFamily: fontes.textoForte, fontSize: 11, color: cor }}>{texto}</Text>
    </View>
  );
}

/** Grupo de opções em "pílulas" (escolha única). */
export function Opcoes<T extends string>({ opcoes, valor, onChange, desabilitadas = [] }: {
  opcoes: { valor: T; rotulo: string }[];
  valor: T;
  onChange: (valor: T) => void;
  desabilitadas?: T[];
}) {
  const tema = useTema();
  return (
    <View accessibilityRole="radiogroup" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
      {opcoes.map((opcao) => {
        const sel = opcao.valor === valor;
        const off = desabilitadas.includes(opcao.valor);
        return (
          <Pressable
            key={opcao.valor}
            accessibilityRole="radio"
            accessibilityState={{ selected: sel, disabled: off }}
            disabled={off}
            onPress={() => onChange(opcao.valor)}
            style={{
              paddingHorizontal: 14, height: 36, borderRadius: 18, justifyContent: 'center',
              backgroundColor: sel ? tema.botao : tema.superficie, opacity: off ? 0.45 : 1,
              borderWidth: sel ? 0 : 1, borderColor: tema.borda,
            }}
          >
            <Text style={{ fontFamily: fontes.textoForte, fontSize: 13, color: sel ? tema.botaoTexto : tema.texto }}>{opcao.rotulo}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

/** Campo de texto no padrão VIEX. */
export function Campo({ valor, onChange, placeholder, rotulo, teclado = 'default', prefixo, seguro, maiusculas = 'none' }: {
  valor: string;
  onChange: (texto: string) => void;
  placeholder?: string;
  rotulo: string;
  teclado?: 'default' | 'number-pad' | 'decimal-pad' | 'email-address' | 'phone-pad';
  prefixo?: string;
  /** Esconde o texto (senha). */
  seguro?: boolean;
  maiusculas?: 'none' | 'words';
}) {
  const tema = useTema();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', height: 50, borderRadius: 12, borderWidth: 1, borderColor: tema.borda, paddingHorizontal: 14, gap: 6, backgroundColor: tema.fundo }}>
      {prefixo ? <Texto forte>{prefixo}</Texto> : null}
      <TextInput
        value={valor}
        onChangeText={onChange}
        placeholder={placeholder}
        placeholderTextColor={tema.textoSuave}
        keyboardType={teclado}
        autoCapitalize={maiusculas}
        secureTextEntry={seguro}
        accessibilityLabel={rotulo}
        style={{ flex: 1, height: '100%', color: tema.texto, fontFamily: fontes.texto, fontSize: 16 }}
      />
    </View>
  );
}
