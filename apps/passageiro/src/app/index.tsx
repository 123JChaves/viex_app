import { Pressable, View } from 'react-native';
import { router } from 'expo-router';
import { CATEGORIAS, nomeCategoria, reais, saudacao } from '@viex/dominio';
import { Botao, Cartao, Esqueleto, Marca, Rotulo, Surgir, Tela, Texto, Titulo, useSessao, useTema } from '@viex/ui';

import { useSaldo } from '../casos/useSaldo';

const resumoCategoria = { comum: 'Econômico', executivo: 'Sedã completo', premium: 'Alto padrão' } as const;

export default function Inicio() {
  const tema = useTema();
  const saldo = useSaldo();
  const { usuario, sair } = useSessao();
  const primeiroNome = usuario.nome.split(' ')[0];
  return (
    <Tela style={{ justifyContent: 'space-between' }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <Marca />
        <Pressable accessibilityRole="button" onPress={() => router.push('/carteira')} style={{ alignItems: 'flex-end' }}>
          <Rotulo cor={tema.textoSuave}>Saldo VIEX</Rotulo>
          {saldo === null
            ? <Esqueleto largura={84} altura={16} style={{ marginTop: 4 }} />
            : <Surgir><Texto forte style={{ color: tema.dourado }}>{reais(saldo)}</Texto></Surgir>}
        </Pressable>
      </View>

      <View style={{ gap: 16 }}>
        <View style={{ gap: 6 }}>
          <Rotulo>{`${saudacao(new Date().getHours())}, ${primeiroNome}`}</Rotulo>
          <Titulo>Para onde vamos hoje?</Titulo>
        </View>
        <Pressable
          accessibilityRole="button"
          onPress={() => router.push('/categoria')}
          style={{ height: 56, borderRadius: 16, borderWidth: 1, borderColor: tema.borda, backgroundColor: tema.destaque, justifyContent: 'center', paddingHorizontal: 18 }}
        >
          <Texto suave tamanho={16}>Buscar destino</Texto>
        </Pressable>
        <Rotulo cor={tema.textoSuave}>Nossas categorias</Rotulo>
        <View style={{ flexDirection: 'row', gap: 8 }}>
          {CATEGORIAS.map((categoria) => {
            const premium = categoria === 'premium';
            return (
              <Cartao key={categoria} style={[{ flex: 1, gap: 2 }, premium && { borderWidth: 1, borderColor: tema.dourado }]}>
                <Titulo tamanho={14} style={premium ? { color: tema.dourado } : undefined}>{nomeCategoria(categoria)}</Titulo>
                <Texto suave tamanho={11}>{resumoCategoria[categoria]}</Texto>
              </Cartao>
            );
          })}
        </View>
        <Botao titulo="Pedir corrida" onPress={() => router.push('/categoria')} />
        <Texto suave tamanho={11} style={{ textAlign: 'center', letterSpacing: 2 }}>CAMPO MOURÃO · PR</Texto>
        <Pressable accessibilityRole="button" onPress={sair} style={{ alignSelf: 'center', padding: 6 }}>
          <Texto suave tamanho={13}>Sair da conta</Texto>
        </Pressable>
      </View>
    </Tela>
  );
}
