// Identidade visual do VIEX, seguindo as cores e fontes do site viexapp.com.br.
import { useSyncExternalStore } from 'react';
import { useColorScheme } from 'react-native';

export const marca = {
  navy: '#001B38',
  navy2: '#06264A',
  navy3: '#0C3260',
  ink: '#00122A',
  gold: '#A18A54',
  gold2: '#C9AD6E',
  gold3: '#E6D3A3',
  goldSoft: '#F5EFE1',
  cream: '#F8F5EE',
  text: '#0B1F38',
  muted: '#5D6B7D',
  border: '#EBE6DA',
};

export type Tema = {
  escuro: boolean;
  fundo: string;
  superficie: string;
  superficieBorda: string;
  destaque: string;
  texto: string;
  textoSuave: string;
  dourado: string;
  borda: string;
  trilho: string;
  botao: string;
  botaoTexto: string;
  sucesso: string;
  alerta: string;
  coluna: string;
  colunaAtual: string;
  /** Cor de fundo das caixas de "carregando" (o brilho passa por cima). */
  esqueleto: string;
  marca: number;
};

export const escuro: Tema = {
  escuro: true,
  fundo: marca.navy,
  superficie: marca.navy2,
  superficieBorda: 'transparent',
  destaque: marca.navy3,
  texto: marca.cream,
  textoSuave: '#A9B4C2',
  dourado: marca.gold2,
  borda: 'rgba(201,173,110,0.35)',
  trilho: marca.navy3,
  botao: marca.gold2,
  botaoTexto: marca.navy,
  sucesso: '#7FD6A4',
  alerta: '#F2A7A7',
  coluna: 'rgba(230,211,163,0.30)',
  colunaAtual: marca.gold2,
  esqueleto: 'rgba(230,211,163,0.12)',
  marca: require('../assets/marca-viex-claro.png'),
};

export const claro: Tema = {
  escuro: false,
  fundo: '#FFFFFF',
  superficie: marca.goldSoft,
  superficieBorda: 'transparent',
  destaque: marca.cream,
  texto: marca.text,
  textoSuave: marca.muted,
  dourado: marca.gold,
  borda: 'rgba(161,138,84,0.35)',
  trilho: marca.border,
  botao: marca.navy,
  botaoTexto: marca.cream,
  sucesso: '#166534',
  alerta: '#B42318',
  coluna: marca.gold3,
  colunaAtual: marca.gold,
  esqueleto: 'rgba(161,138,84,0.18)',
  marca: require('../assets/marca-viex.png'),
};

/** Branco com as caixas cor gelo (app do motorista). Não muda com o modo escuro do celular. */
export const gelo: Tema = {
  ...claro,
  fundo: '#FFFFFF',
  superficie: '#F1F4F7',
  destaque: '#F1F4F7',
  borda: '#DDE3EA',
  trilho: '#E4E9EF',
  esqueleto: '#E4E9EF',
};

/** Escuro neutro, par do gelo (app do motorista, escolhido em Configurações). */
export const noite: Tema = {
  escuro: true,
  fundo: '#121417',
  superficie: '#1D2126',
  superficieBorda: 'transparent',
  destaque: '#1D2126',
  texto: '#F1F4F7',
  textoSuave: '#9AA4AF',
  dourado: marca.gold2,
  borda: '#2E343C',
  trilho: '#2A3038',
  botao: '#F1F4F7',
  botaoTexto: '#121417',
  sucesso: '#7FD6A4',
  alerta: '#F2A7A7',
  coluna: 'rgba(241,244,247,0.18)',
  colunaAtual: marca.gold2,
  esqueleto: '#2A3038',
  marca: require('../assets/marca-viex-claro.png'),
};

/** "Escuro azul" do motorista: escuro com detalhes em azul (sem marinho e sem dourado). */
export const abismo: Tema = {
  ...noite,
  fundo: '#081226',
  superficie: '#102142',
  destaque: '#102142',
  texto: '#F1F4F7',
  textoSuave: '#93A7C6',
  dourado: '#163A7A',
  borda: '#1C3460',
  trilho: '#1A3058',
  botao: '#0E2550',
  botaoTexto: '#FFFFFF',
  coluna: 'rgba(22,58,122,0.40)',
  colunaAtual: '#163A7A',
  esqueleto: '#1A3058',
};

/** "Mapa" do motorista: nas cores da paleta clássica do mapa do Google (chão bege-claro, ruas brancas, azul da água, verde dos parques). */
export const mapa: Tema = {
  ...claro,
  fundo: '#F2EFE9',
  superficie: '#FFFFFF',
  superficieBorda: '#E0DCD2',
  destaque: '#FFFFFF',
  texto: '#2B2B2B',
  textoSuave: '#6B6B6B',
  dourado: '#3A7BBF',
  borda: '#E0DCD2',
  trilho: '#E8E4DA',
  botao: '#3A7BBF',
  botaoTexto: '#FFFFFF',
  sucesso: '#3F8F3A',
  alerta: '#C62828',
  coluna: '#AADAFF',
  colunaAtual: '#3A7BBF',
  esqueleto: '#E8E4DA',
};

let temaFixo: Tema | null = null;
const ouvintes = new Set<() => void>();
const assinar = (ouvinte: () => void) => {
  ouvintes.add(ouvinte);
  return () => { ouvintes.delete(ouvinte); };
};
const lerTemaFixo = () => temaFixo;

/** Faz o app usar sempre este tema, sem seguir o modo do celular. As telas abertas trocam na hora. */
export function fixarTema(tema: Tema) {
  temaFixo = tema;
  ouvintes.forEach((ouvinte) => ouvinte());
}

export const fontes = {
  titulo: 'Sora_600SemiBold',
  tituloForte: 'Sora_700Bold',
  texto: 'Inter_400Regular',
  textoMedio: 'Inter_500Medium',
  textoForte: 'Inter_600SemiBold',
  textoNegrito: 'Inter_700Bold',
};

/** Tema do sistema: segue o modo claro ou escuro do celular (ou o tema fixo do app). */
export function useTema(): Tema {
  const fixo = useSyncExternalStore(assinar, lerTemaFixo, lerTemaFixo);
  const modo = useColorScheme();
  if (fixo) return fixo;
  return modo === 'dark' ? escuro : claro;
}
