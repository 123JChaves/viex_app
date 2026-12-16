// Identidade visual do VIEX, seguindo as cores e fontes do site viexapp.com.br.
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
  marca: require('../assets/marca-viex.png'),
};

export const fontes = {
  titulo: 'Sora_600SemiBold',
  tituloForte: 'Sora_700Bold',
  texto: 'Inter_400Regular',
  textoMedio: 'Inter_500Medium',
  textoForte: 'Inter_600SemiBold',
  textoNegrito: 'Inter_700Bold',
};

/** Tema do sistema: segue o modo claro ou escuro do celular. */
export function useTema(): Tema {
  return useColorScheme() === 'dark' ? escuro : claro;
}
