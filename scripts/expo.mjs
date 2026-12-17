// Roda o Expo de um app com as variáveis do .env da raiz.
// Uso (dentro de apps/<app>): node ../../scripts/expo.mjs start [opções do expo]
// Com --tunnel, o app no celular também precisa achar a API pela internet:
// usa EXPO_PUBLIC_API_URL ou, se estiver vazio, o endereço do túnel do
// "npm run ngrok", lido do painel local do ngrok (127.0.0.1:4041).
import { spawn } from 'node:child_process';
import { createRequire } from 'node:module';
import { join } from 'node:path';

import { carregarEnvDaRaiz, urlDaApi } from './env.mjs';

const args = process.argv.slice(2);
// Menos processos montando o app ao mesmo tempo: no Windows, com o Docker
// ligado, o padrão (um por núcleo) faz o Node ficar sem memória no meio do
// bundle ("Fatal process out of memory"). Troque com VIEX_EXPO_WORKERS no .env.
const limitarWorkers = args[0] === 'start' && !args.includes('--max-workers');
const comTunel = args.includes('--tunnel');
const carregou = carregarEnvDaRaiz();

if (comTunel && !process.env.EXPO_PUBLIC_API_URL) {
  const tunel = await enderecoDoTunel();
  if (!tunel) {
    console.error(`[viex] O túnel da API não está ligado, e pelo túnel o celular não alcança o computador.
        Rode "npm run api", depois "npm run ngrok", e rode este comando de novo.`);
    process.exit(1);
  }
  process.env.EXPO_PUBLIC_API_URL = tunel;
}
process.env.EXPO_PUBLIC_API_URL = urlDaApi();
console.log(`[viex] ${carregou ? '.env da raiz carregado' : 'sem .env na raiz'}; API em ${process.env.EXPO_PUBLIC_API_URL}`);

if (comTunel) {
  const api = process.env.EXPO_PUBLIC_API_URL;
  if (/localhost|127\.0\.0\.1/.test(api)) {
    console.warn(`[viex] Atenção: pelo túnel o celular não alcança ${api}.
        Ligue o túnel da API com "npm run ngrok" e rode este comando de novo.`);
  } else {
    // Confere se a API responde pelo endereço público antes de abrir o app.
    fetch(`${api}/health`, { headers: { 'ngrok-skip-browser-warning': '1' }, signal: AbortSignal.timeout(5000) })
      .then((resposta) => console.log(resposta.ok ? `[viex] API respondendo em ${api}` : `[viex] A API respondeu ${resposta.status} em ${api}`))
      .catch(() => console.warn(`[viex] A API não respondeu em ${api}. Ela está rodando? O "npm run ngrok" está ligado?`));
  }
}

const cli = createRequire(join(process.cwd(), 'package.json')).resolve('expo/bin/cli');
// O túnel do Expo (--tunnel ngrok) usa o ngrok do próprio Expo, com a conta
// do Expo. O seu NGROK_AUTHTOKEN fica só para o túnel da API (npm run ngrok).
const envDoExpo = { ...process.env };
delete envDoExpo.NGROK_AUTHTOKEN;
if (limitarWorkers) args.push('--max-workers', process.env.VIEX_EXPO_WORKERS || '2');
const filho = spawn(process.execPath, [cli, ...args], { stdio: 'inherit', env: envDoExpo });
filho.on('exit', (codigo) => process.exit(codigo ?? 0));

// enderecoDoTunel pergunta ao ngrok do VIEX (npm run ngrok) qual endereço ele
// recebeu. Vazio se o túnel não estiver ligado.
async function enderecoDoTunel() {
  try {
    const resposta = await fetch('http://127.0.0.1:4041/api/tunnels', { signal: AbortSignal.timeout(3000) });
    const { tunnels = [] } = await resposta.json();
    return tunnels.map((tunel) => tunel.public_url).find((url) => url?.startsWith('https://')) ?? '';
  } catch {
    return '';
  }
}
