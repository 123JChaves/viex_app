// Valida a mensagem de commit no padrão Conventional Commits.
// Chamado pelo hook .husky/commit-msg.
const fs = require('fs');

const arquivo = process.argv[2];
if (!arquivo) process.exit(0);

const msg = fs.readFileSync(arquivo, 'utf8').trim();
const padrao = /^(feat|fix|docs|style|refactor|test|chore|perf|ci|build|revert)(\([\w\-./]+\))?!?: .{3,}/;

if (msg.startsWith('Merge ') || msg.startsWith('Revert "')) process.exit(0);

if (!padrao.test(msg)) {
  console.error('Mensagem de commit inválida.');
  console.error('Use: <tipo>(escopo opcional): descrição');
  console.error('Tipos: feat, fix, docs, style, refactor, test, chore, perf, ci, build, revert');
  console.error('Exemplo: feat(carteira): desconta taxa ao finalizar corrida');
  process.exit(1);
}
