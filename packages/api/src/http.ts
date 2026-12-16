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

/** GET (ou outro método) que devolve o JSON da resposta; 204 vira null. */
export async function chamar<T>(caminho: string, init?: { method?: string; body?: unknown }): Promise<T | null> {
  const temCorpo = init?.body !== undefined;
  const headers: Record<string, string> = {};
  if (temCorpo) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = `Bearer ${token}`;
  // Pelo ngrok gratuito, sem este cabeçalho o navegador recebe uma página de aviso no lugar do JSON.
  if (baseUrl.includes('ngrok')) headers['ngrok-skip-browser-warning'] = '1';
  const resposta = await fetch(baseUrl + caminho, {
    method: init?.method ?? 'GET',
    headers,
    body: temCorpo ? JSON.stringify(init.body) : undefined,
  });
  if (resposta.status === 204) return null;
  const dados = await resposta.json().catch(() => ({}));
  if (resposta.status === 401 && token) aoPerderAcesso?.();
  if (!resposta.ok) throw new ErroApi(resposta.status, (dados as { erro?: string }).erro ?? `Erro ${resposta.status}`);
  return dados as T;
}

export const enviar = <T>(caminho: string, body: unknown = {}) => chamar<T>(caminho, { method: 'POST', body });
