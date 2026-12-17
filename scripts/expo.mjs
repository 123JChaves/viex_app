// Roda o Expo de um app com as variáveis do .env da raiz.
// Uso (dentro de apps/<app>): node ../../scripts/expo.mjs start [opções do expo]
// O "--tunnel ngrok" é o túnel do próprio Expo (conta do Expo), só para o
// celular baixar o código do app; a API vai pelo túnel do Cloudflare.
// Com --tunnel, o app no celular também precisa achar a API pela internet:
// usa EXPO_PUBLIC_API_URL ou, se estiver vazio, o endereço do túnel do
// "npm run tunel" (Cloudflare), lido em 127.0.0.1:4041/quicktunnel.
import { spawn } from 'node:child_process';
import { createRequire } from 'node:module';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { basename, join } from 'node:path';

import { carregarEnvDaRaiz, urlDaApi } from './env.mjs';

const args = process.argv.slice(2);
// Menos processos montando o app ao mesmo tempo: no Windows, com o Docker
// ligado, o padrão (um por núcleo) faz o Node ficar sem memória no meio do
// bundle ("Fatal process out of memory"). Troque com VIEX_EXPO_WORKERS no .env.
const limitarWorkers = args[0] === 'start' && !args.includes('--max-workers');
const comTunel = args.includes('--tunnel');
const carregou = carregarEnvDaRaiz();

// Sem EXPO_PUBLIC_API_URL no .env, o app usa o túnel da API (npm run tunel)
// quando ele está ligado, com ou sem o túnel do Expo.
if (args[0] === 'start' && !process.env.EXPO_PUBLIC_API_URL) {
  const tunel = await enderecoDoTunel();
  if (tunel) process.env.EXPO_PUBLIC_API_URL = tunel;
}
if (comTunel && !process.env.EXPO_PUBLIC_API_URL) {
  console.error(`[viex] O túnel da API não está ligado, e pelo túnel o celular não alcança o computador.
        Rode "npm run api", depois "npm run tunel", e rode este comando de novo.`);
  process.exit(1);
}
process.env.EXPO_PUBLIC_API_URL = urlDaApi();
console.log(`[viex] ${carregou ? '.env da raiz carregado' : 'sem .env na raiz'}; API em ${process.env.EXPO_PUBLIC_API_URL}`);

if (comTunel || /trycloudflare/.test(process.env.EXPO_PUBLIC_API_URL)) {
  const api = process.env.EXPO_PUBLIC_API_URL;
  if (/localhost|127\.0\.0\.1/.test(api)) {
    console.warn(`[viex] Atenção: pelo túnel o celular não alcança ${api}.
        Ligue o túnel da API com "npm run tunel" e rode este comando de novo.`);
  } else {
    // Confere se a API responde pelo endereço público. Um túnel recém-ligado
    // leva alguns segundos para começar a responder, então tenta por até 40 s.
    conferirApi(api);
  }
}

const cli = createRequire(join(process.cwd(), 'package.json')).resolve('expo/bin/cli');
// O túnel do Expo (--tunnel ngrok) usa o ngrok do próprio Expo, com a conta
// do Expo. O seu NGROK_AUTHTOKEN não entra nele.
const envDoExpo = { ...process.env };
delete envDoExpo.NGROK_AUTHTOKEN;
if (limitarWorkers) args.push('--max-workers', process.env.VIEX_EXPO_WORKERS || '1');
// Porta do Metro fora da 8081 (padrão do Expo), que fica livre para outros
// projetos, como o frontend do app-moove. Cada app tem a sua, para rodarem
// juntos. Troque com VIEX_METRO_PORT no .env.
const PORTAS_DO_METRO = { motorista: '8082', passageiro: '8083', admin: '8084' };
if (args[0] === 'start' && !args.includes('--port') && !args.includes('-p')) {
  args.push('--port', process.env.VIEX_METRO_PORT || PORTAS_DO_METRO[basename(process.cwd())] || '8082');
}
// O endereço da API entra no código do app na hora de montar. Se ele mudou
// desde a última vez (o túnel sorteia um novo), limpa o cache do Metro; se
// não mudou, aproveita o cache, que gasta bem menos memória.
if (args[0] === 'start' && apiMudou(process.env.EXPO_PUBLIC_API_URL) && !args.includes('-c') && !args.includes('--clear')) {
  console.log('[viex] Endereço da API mudou: limpando o cache do Metro.');
  args.push('--clear');
}
const filho = spawn(process.execPath, [cli, ...args], { stdio: 'inherit', env: envDoExpo });
filho.on('exit', (codigo) => process.exit(codigo ?? 0));

// enderecoDoTunel pergunta ao túnel do VIEX (npm run tunel) qual endereço
// ele recebeu. Logo depois de ligar o túnel o endereço demora uns segundos.
// Vazio se o túnel não estiver ligado.
async function enderecoDoTunel() {
  for (let tentativa = 0; tentativa < 10; tentativa++) {
    try {
      const resposta = await fetch('http://127.0.0.1:4041/quicktunnel', { signal: AbortSignal.timeout(3000) });
      const { hostname } = await resposta.json();
      if (hostname) return `https://${hostname}`;
    } catch {
      if (tentativa > 0) return '';
    }
    await new Promise((pronto) => setTimeout(pronto, 1500));
  }
  return '';
}

async function conferirApi(api) {
  for (let tentativa = 0; tentativa < 8; tentativa++) {
    try {
      const resposta = await fetch(`${api}/health`, { headers: { 'ngrok-skip-browser-warning': '1' }, signal: AbortSignal.timeout(5000) });
      const corpo = await resposta.text();
      if (resposta.ok && corpo.includes('"ok"')) {
        console.log(`[viex] API do VIEX respondendo em ${api}`);
        return;
      }
      if (resposta.ok) {
        console.warn(`[viex] Quem responde em ${api} não é a API do VIEX (${corpo.slice(0, 60)}).`);
        return;
      }
    } catch {
      // túnel ainda nascendo: tenta de novo
    }
    await new Promise((pronto) => setTimeout(pronto, 5000));
  }
  console.warn(`[viex] A API não respondeu em ${api}. Confira se "npm run api" está no ar (npm run api:logs).`);
}

// apiMudou guarda o último endereço usado por este app em .expo/ e diz se mudou.
function apiMudou(url) {
  const pasta = join(process.cwd(), '.expo');
  const arquivo = join(pasta, 'viex-api-url.txt');
  const antes = existsSync(arquivo) ? readFileSync(arquivo, 'utf8') : '';
  if (antes === url) return false;
  mkdirSync(pasta, { recursive: true });
  writeFileSync(arquivo, url);
  return true;
}
