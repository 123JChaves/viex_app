import { ReactNode, useCallback, useEffect, useState } from 'react';
import { View } from 'react-native';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import * as SplashScreen from 'expo-splash-screen';
import { useFonts, Sora_600SemiBold, Sora_700Bold } from '@expo-google-fonts/sora';
import { Inter_400Regular, Inter_500Medium, Inter_600SemiBold, Inter_700Bold } from '@expo-google-fonts/inter';

import type { Papel } from '@viex/api';

import { AberturaViex } from './AberturaViex';
import { ProvedorSessao, useSessaoOpcional } from './sessao';
import { TelaAcesso } from './TelaAcesso';
import { useTema } from './tema';

SplashScreen.preventAutoHideAsync();

/**
 * Raiz comum dos três apps: carrega as fontes do VIEX (Sora e Inter),
 * ajusta a barra de status ao tema e monta a navegação em pilha.
 * Com `abertura`, mostra a logo animada do VIEX antes do app.
 * Com `papel`, o app exige login: mostra a tela de entrar até o usuário entrar.
 */
export function RaizViex({ children, abertura = false, papel }: { children?: ReactNode; abertura?: boolean; papel?: Papel }) {
  const tema = useTema();
  const [mostrarAbertura, setMostrarAbertura] = useState(abertura);
  const terminarAbertura = useCallback(() => setMostrarAbertura(false), []);
  const [prontas, erro] = useFonts({ Sora_600SemiBold, Sora_700Bold, Inter_400Regular, Inter_500Medium, Inter_600SemiBold, Inter_700Bold });

  useEffect(() => {
    if (prontas || erro) SplashScreen.hideAsync();
  }, [prontas, erro]);

  if (!prontas && !erro) return null;

  return (
    <View style={{ flex: 1, backgroundColor: tema.fundo }}>
      <StatusBar style={!mostrarAbertura && tema.escuro ? 'light' : 'dark'} />
      {papel ? (
        <ProvedorSessao papel={papel}>
          <SoLogado>{children ?? <Pilha />}</SoLogado>
        </ProvedorSessao>
      ) : (
        children ?? <Pilha />
      )}
      {mostrarAbertura && <AberturaViex aoTerminar={terminarAbertura} />}
    </View>
  );
}

function Pilha() {
  const tema = useTema();
  return <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: tema.fundo } }} />;
}

/** Mostra o app só para quem entrou; antes disso, a tela de entrar. */
function SoLogado({ children }: { children: ReactNode }) {
  const sessao = useSessaoOpcional();
  if (sessao?.carregando) return <View style={{ flex: 1 }} />;
  if (!sessao?.usuario) return <TelaAcesso />;
  return <>{children}</>;
}
