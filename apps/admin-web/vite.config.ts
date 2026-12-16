import { resolve } from 'node:path';
import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

// As variáveis vêm do .env da raiz do projeto (o mesmo da API e dos apps).
const RAIZ = resolve(import.meta.dirname, '../..');

// Em produção o nginx serve o painel em https://<domínio>/admin/ e a API no
// mesmo domínio. No desenvolvimento, o Vite repassa /v1 para o backend local.
export default defineConfig(({ mode, command }) => {
  const env = { ...loadEnv(mode, RAIZ, ''), ...process.env };
  const backend = env.VIEX_BACKEND || `http://localhost:${env.PORT || 8000}`;
  return {
    // No computador abre direto em http://localhost:5180; o /admin/ é só no servidor.
    base: command === 'build' ? '/admin/' : '/',
    envDir: RAIZ,
    plugins: [react()],
    server: { port: 5180, proxy: { '/v1': backend, '/health': backend } },
    preview: { port: 5180, proxy: { '/v1': backend, '/health': backend } },
  };
});
