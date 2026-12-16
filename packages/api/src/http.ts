// Cliente HTTP da API do VIEX. Cada app define o endereço ao iniciar,
// com definirApiUrl() (ver src/config.ts de cada app).
let baseUrl = 'http://localhost:8000';

export function definirApiUrl(url: string | undefined) {
  if (url) baseUrl = url.replace(/\/+$/, '');
}

export const apiUrl = () => baseUrl;

// Token de acesso do usuário logado (vai no cabeçalho Authorization).
let token: string | null = null;
let aoPerderAcesso: (() => void) | null = null;

export function definirToken(novo: string | null) {
  token = novo;
}

/** Chamado quando a API recusa o token (vencido ou inválido): o app volta para o login. */
export function quandoPerderAcesso(acao: (() => void) | null) {
  aoPerderAcesso = acao;
}

/** Erro de negócio devolvido pela API, com a mensagem pronta para mostrar. */
export class ErroApi extends Error {
  constructor(public status: number, mensagem: string) {
    super(mensagem);
  }
}

function cabecalhos(tipo?: string): Record<string, string> {
  const headers: Record<string, string> = {};
  if (tipo) headers['Content-Type'] = tipo;
  if (token) headers.Authorization = `Bearer ${token}`;
  // Pelo ngrok gratuito, sem este cabeçalho o navegador recebe uma página de aviso no lugar do JSON.
  if (baseUrl.includes('ngrok')) headers['ngrok-skip-browser-warning'] = '1';
  return headers;
}

async function falhou(resposta: Response): Promise<never> {
  const dados = await resposta.json().catch(() => ({}));
  if (resposta.status === 401 && token) aoPerderAcesso?.();
  throw new ErroApi(resposta.status, (dados as { erro?: string }).erro ?? `Erro ${resposta.status}`);
}

/** GET (ou outro método) que devolve o JSON da resposta; 204 vira null. */
export async function chamar<T>(caminho: string, init?: { method?: string; body?: unknown }): Promise<T | null> {
  const temCorpo = init?.body !== undefined;
  const resposta = await fetch(baseUrl + caminho, {
    method: init?.method ?? 'GET',
    headers: cabecalhos(temCorpo ? 'application/json' : undefined),
    body: temCorpo ? JSON.stringify(init.body) : undefined,
  });
  if (resposta.status === 204) return null;
  if (!resposta.ok) return falhou(resposta);
  return (await resposta.json().catch(() => ({}))) as T;
}

/** PUT com o arquivo cru no corpo (foto de documento). Devolve o JSON da resposta. */
export async function enviarArquivo<T>(caminho: string, arquivo: Blob): Promise<T> {
  const resposta = await fetch(baseUrl + caminho, { method: 'PUT', headers: cabecalhos(arquivo.type || 'application/octet-stream'), body: arquivo });
  if (!resposta.ok) return falhou(resposta);
  return (await resposta.json()) as T;
}

/** Endereço e cabeçalhos para o <Image> do React Native mostrar uma imagem protegida. */
export function imagemComAcesso(caminho: string) {
  return { uri: baseUrl + caminho, headers: cabecalhos() };
}

/** GET de um arquivo (imagem) com o token; devolve o Blob. */
export async function baixar(caminho: string): Promise<Blob> {
  const resposta = await fetch(baseUrl + caminho, { headers: cabecalhos() });
  if (!resposta.ok) return falhou(resposta);
  return resposta.blob();
}

export const enviar = <T>(caminho: string, body: unknown = {}) => chamar<T>(caminho, { method: 'POST', body });
