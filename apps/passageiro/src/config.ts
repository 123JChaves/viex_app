// Configuração do app, carregada uma vez em app/_layout.tsx.
// No celular, aponte EXPO_PUBLIC_API_URL para o IP do computador, por exemplo
// http://192.168.0.10:8000, porque "localhost" no celular é o próprio celular.
import { definirApiUrl } from '@viex/api';

definirApiUrl(process.env.EXPO_PUBLIC_API_URL);
