import { ReactNode } from 'react';
import { ActivityIndicator, Image, Pressable, StyleProp, StyleSheet, Text, TextInput, TextStyle, View, ViewStyle } from 'react-native';
import { router } from 'expo-router';
import Svg, { Path } from 'react-native-svg';
import { SafeAreaView } from 'react-native-safe-area-context';

import { fontes, useTema } from './tema';

export function Tela({ children, style }: { children: ReactNode; style?: StyleProp<ViewStyle> }) {
  const t = useTema();
  return (
    <SafeAreaView style={[{ flex: 1, backgroundColor: t.fundo }]}>
      <View style={[{ flex: 1, padding: 20, gap: 14 }, style]}>{children}</View>
    </SafeAreaView>
  );
}

export function Marca({ altura = 28 }: { altura?: number }) {
  const t = useTema();
  return <Image source={t.marca} accessibilityLabel="VIEX" style={{ height: altura, width: altura * (378 / 212) }} resizeMode="contain" />;
}

export function Cabecalho({ titulo }: { titulo: string }) {
  const t = useTema();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Voltar"
        onPress={() => router.back()}
        style={{ width: 44, height: 44, borderRadius: 22, borderWidth: 1, borderColor: t.borda, alignItems: 'center', justifyContent: 'center' }}
      >
        <Svg width={20} height={20} viewBox="0 0 24 24" fill="none" stroke={t.dourado} strokeWidth={2}>
          <Path d="M15 5l-7 7 7 7" />
        </Svg>
      </Pressable>
      <Titulo tamanho={20}>{titulo}</Titulo>
    </View>
  );
}

export function Titulo({ children, tamanho = 26, style }: { children: ReactNode; tamanho?: number; style?: StyleProp<TextStyle> }) {
  const t = useTema();
  return <Text style={[{ fontFamily: fontes.titulo, fontSize: tamanho, color: t.texto, letterSpacing: -0.4 }, style]}>{children}</Text>;
}

export function Rotulo({ children, cor }: { children: ReactNode; cor?: string }) {
  const t = useTema();
  return (
    <Text style={{ fontFamily: fontes.textoForte, fontSize: 11, letterSpacing: 2, textTransform: 'uppercase', color: cor ?? t.dourado }}>
      {children}
    </Text>
  );
}

export function Texto({ children, suave, forte, tamanho = 14, style }: { children: ReactNode; suave?: boolean; forte?: boolean; tamanho?: number; style?: StyleProp<TextStyle> }) {
  const t = useTema();
  return (
    <Text style={[{ fontFamily: forte ? fontes.textoForte : fontes.texto, fontSize: tamanho, color: suave ? t.textoSuave : t.texto }, style]}>
      {children}
    </Text>
  );
}

export function Cartao({ children, style, destaque }: { children: ReactNode; style?: StyleProp<ViewStyle>; destaque?: boolean }) {
  const t = useTema();
  return (
    <View
      style={[
        { backgroundColor: destaque ? t.destaque : t.superficie, borderRadius: 16, padding: 14, gap: 8 },
        destaque && { borderWidth: 1, borderColor: t.borda, borderRadius: 22, padding: 18 },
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
  const t = useTema();
  const principal = variante === 'principal';
  const cor = variante === 'perigo' ? t.alerta : principal ? t.botaoTexto : t.texto;
  return (
    <Pressable
      accessibilityRole="button"
      disabled={desabilitado || carregando}
      onPress={onPress}
      style={({ pressed }) => [
        estilos.botao,
        principal ? { backgroundColor: t.botao } : { borderWidth: 1, borderColor: variante === 'perigo' ? t.alerta : t.borda },
        (pressed || desabilitado) && { opacity: 0.7 },
      ]}
    >
      {carregando ? <ActivityIndicator color={cor} /> : <Text style={{ fontFamily: fontes.textoNegrito, fontSize: 16, color: cor }}>{titulo}</Text>}
    </Pressable>
  );
}

export function Barra({ valor, marcador }: { valor: number; marcador?: number }) {
  const t = useTema();
  return (
    <View style={{ height: 6, borderRadius: 3, backgroundColor: t.trilho }}>
      <View style={{ width: `${Math.max(0, Math.min(100, valor))}%`, height: 6, borderRadius: 3, backgroundColor: t.dourado }} />
      {marcador !== undefined && (
        <View style={{ position: 'absolute', left: `${marcador}%`, top: -3, width: 2, height: 12, backgroundColor: t.alerta }} />
      )}
    </View>
  );
}

export function Linha({ rotulo, valor, cor }: { rotulo: string; valor: string; cor?: string }) {
  const t = useTema();
  return (
    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
      <Texto suave>{rotulo}</Texto>
      <Text style={{ fontFamily: fontes.textoForte, fontSize: 14, color: cor ?? t.texto }}>{valor}</Text>
    </View>
  );
}

export function Erro({ mensagem }: { mensagem: string | null }) {
  const t = useTema();
  if (!mensagem) return null;
  return <Text style={{ fontFamily: fontes.textoMedio, fontSize: 13, color: t.alerta }}>{mensagem}</Text>;
}

const estilos = StyleSheet.create({
  botao: { height: 56, borderRadius: 28, alignItems: 'center', justifyContent: 'center', paddingHorizontal: 20 },
});

export function Selo({ texto, tom = 'neutro' }: { texto: string; tom?: 'neutro' | 'dourado' | 'sucesso' | 'alerta' }) {
  const t = useTema();
  const cor = tom === 'dourado' ? t.dourado : tom === 'sucesso' ? t.sucesso : tom === 'alerta' ? t.alerta : t.textoSuave;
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
  onChange: (v: T) => void;
  desabilitadas?: T[];
}) {
  const t = useTema();
  return (
    <View accessibilityRole="radiogroup" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
      {opcoes.map((o) => {
        const sel = o.valor === valor;
        const off = desabilitadas.includes(o.valor);
        return (
          <Pressable
            key={o.valor}
            accessibilityRole="radio"
            accessibilityState={{ selected: sel, disabled: off }}
            disabled={off}
            onPress={() => onChange(o.valor)}
            style={{
              paddingHorizontal: 14, height: 36, borderRadius: 18, justifyContent: 'center',
              backgroundColor: sel ? t.botao : t.superficie, opacity: off ? 0.45 : 1,
              borderWidth: sel ? 0 : 1, borderColor: t.borda,
            }}
          >
            <Text style={{ fontFamily: fontes.textoForte, fontSize: 13, color: sel ? t.botaoTexto : t.texto }}>{o.rotulo}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

/** Campo de texto no padrão VIEX. */
export function Campo({ valor, onChange, placeholder, rotulo, teclado = 'default', prefixo, seguro, maiusculas = 'none' }: {
  valor: string;
  onChange: (v: string) => void;
  placeholder?: string;
  rotulo: string;
  teclado?: 'default' | 'number-pad' | 'decimal-pad' | 'email-address' | 'phone-pad';
  prefixo?: string;
  /** Esconde o texto (senha). */
  seguro?: boolean;
  maiusculas?: 'none' | 'words';
}) {
  const t = useTema();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', height: 50, borderRadius: 12, borderWidth: 1, borderColor: t.borda, paddingHorizontal: 14, gap: 6, backgroundColor: t.fundo }}>
      {prefixo ? <Texto forte>{prefixo}</Texto> : null}
      <TextInput
        value={valor}
        onChangeText={onChange}
        placeholder={placeholder}
        placeholderTextColor={t.textoSuave}
        keyboardType={teclado}
        autoCapitalize={maiusculas}
        secureTextEntry={seguro}
        accessibilityLabel={rotulo}
        style={{ flex: 1, height: '100%', color: t.texto, fontFamily: fontes.texto, fontSize: 16 }}
      />
    </View>
  );
}
