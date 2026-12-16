// @viex/api: adaptador HTTP para o backend do VIEX, agrupado por recurso.
export { definirApiUrl, apiUrl, ErroApi, definirToken, quandoPerderAcesso } from './http';
export { acesso, type Acesso, type Papel, type Usuario } from './acesso';
export { corridas, type PedidoCorrida, type AcaoDoMotorista } from './corridas';
export { motoristas } from './motoristas';
export { enderecos } from './enderecos';
export { passageiros, type NovoCartao } from './passageiros';
export { admin } from './admin';
export { useConsulta, useAcao } from './react';
