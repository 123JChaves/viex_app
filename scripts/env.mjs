// Carrega o .env da raiz do projeto no process.env, sem sobrescrever o que
// já existe no ambiente. Usado pelos scripts de desenvolvimento.
import { existsSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

export const RAIZ = join(dirname(fileURLToPath(import.meta.url)), '..');
export const ARQUIVO_ENV = join(RAIZ, '.env');

export function carregarEnvDaRaiz() {
  if (!existsSync(ARQUIVO_ENV)) return false;
  process.loadEnvFile(ARQUIVO_ENV); // Node 21.7+: não sobrescreve variáveis já definidas
  return true;
}

/** Endereço da API para os apps: o do .env ou a API local na porta do .env. */
export function urlDaApi() {
  return process.env.EXPO_PUBLIC_API_URL || `http://localhost:${process.env.PORT || 8000}`;
}
