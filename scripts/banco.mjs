// Sobe o PostgreSQL (e o Adminer, painel do banco no navegador) pelo Docker,
// já configurado. Na primeira vez, cria o .env e uma senha aleatória.
// Uso: npm run banco
import { spawnSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { copyFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { ARQUIVO_ENV, RAIZ } from './env.mjs';

const noWindows = process.platform === 'win32';
const docker = (args, opcoes = {}) => spawnSync('docker', args, { cwd: RAIZ, shell: noWindows, encoding: 'utf8', ...opcoes });

// 1. O .env existe?
if (!existsSync(ARQUIVO_ENV)) {
  copyFileSync(join(RAIZ, '.env.example'), ARQUIVO_ENV);
  console.log('Criei o .env a partir do .env.example.');
}

// 2. Senha do banco e DATABASE_URL (só preenche o que estiver vazio).
let texto = readFileSync(ARQUIVO_ENV, 'utf8');
const valor = (nome) => texto.match(new RegExp(`^${nome}=(.*)$`, 'm'))?.[1].trim() ?? '';
const definir = (nome, v) => {
  const linha = `${nome}=${v}`;
  texto = new RegExp(`^${nome}=.*$`, 'm').test(texto)
    ? texto.replace(new RegExp(`^${nome}=.*$`, 'm'), linha)
    : `${texto.trimEnd()}\n${linha}\n`;
};
const usuario = valor('POSTGRES_USER') || 'viex';
const nomeBanco = valor('POSTGRES_DB') || 'viex';
let mudou = false;
if (!valor('POSTGRES_USER')) { definir('POSTGRES_USER', usuario); mudou = true; }
if (!valor('POSTGRES_DB')) { definir('POSTGRES_DB', nomeBanco); mudou = true; }
if (!valor('POSTGRES_PASSWORD')) {
  definir('POSTGRES_PASSWORD', randomBytes(18).toString('hex'));
  mudou = true;
  console.log('Criei uma senha aleatória para o banco (está no .env, em POSTGRES_PASSWORD).');
}
// O .env.example antigo trazia o exemplo com a palavra SENHA, e o banco do
// Docker saiu da porta 5432 para a 5440: corrige também.
if (!valor('DATABASE_URL') || valor('DATABASE_URL').includes(':SENHA@') || valor('DATABASE_URL').includes('@localhost:5432/')) {
  definir('DATABASE_URL', `postgres://${usuario}:${valor('POSTGRES_PASSWORD')}@localhost:5440/${nomeBanco}?sslmode=disable`);
  mudou = true;
  console.log('Preenchi o DATABASE_URL no .env: a API passa a guardar os dados no banco.');
}
// Chave dos logins: sem ela, todo mundo precisa entrar de novo quando a API reinicia.
if (valor('JWT_SECRET').length < 32) {
  definir('JWT_SECRET', randomBytes(32).toString('hex'));
  mudou = true;
  console.log('Criei a chave dos logins (JWT_SECRET no .env).');
}
if (mudou) writeFileSync(ARQUIVO_ENV, texto);

// 3. Docker rodando?
if (docker(['info'], { stdio: 'ignore' }).status !== 0) {
  console.error('\nO Docker não está rodando. Abra o Docker Desktop, espere ficar "running" e rode de novo: npm run banco');
  process.exit(1);
}

// 4. Sobe o banco e o Adminer.
console.log('\nSubindo o PostgreSQL e o Adminer...');
const subir = docker(['compose', '--profile', 'dev', 'up', '-d', 'postgres', 'adminer'], { stdio: 'inherit' });
if (subir.status !== 0) process.exit(subir.status ?? 1);

// 5. Espera o banco aceitar conexões (até 60 s).
process.stdout.write('Esperando o banco ficar pronto');
let pronto = false;
for (let tentativa = 0; tentativa < 60 && !pronto; tentativa++) {
  pronto = docker(['compose', 'exec', '-T', 'postgres', 'pg_isready', '-U', usuario, '-d', nomeBanco], { stdio: 'ignore' }).status === 0;
  if (!pronto) {
    process.stdout.write('.');
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 1000);
  }
}
console.log(pronto ? ' pronto!' : ' demorou demais. Veja: docker compose logs postgres');
if (!pronto) process.exit(1);

// Mostra quantas tabelas o banco do VIEX tem (a API cria as tabelas ao subir).
const tabelas = docker(['compose', 'exec', '-T', 'postgres', 'psql', '-U', usuario, '-d', nomeBanco, '-Atc',
  "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'"]).stdout?.trim() || '?';

console.log(`
Banco no ar: "${nomeBanco}", com ${tabelas} tabela(s)${tabelas === '0' ? ' (rode npm run api para a API criar as tabelas)' : ''}.
  DBeaver:  Host 127.0.0.1 | Porta 5440 | Banco de dados: ${nomeBanco}
            Usuário: ${usuario} | Senha: a do POSTGRES_PASSWORD no .env
  Adminer:  http://localhost:8090 (Servidor: postgres)
  API:      npm run api
  Parar:    npm run banco:parar   (os dados continuam guardados)
`);
