import type { Carteira, Corrida, DadosCadastro, FotoDocumento, Metas, Motorista, PedidoCorridaDaRua, Ponto } from '@viex/dominio';
import { chamar, enviar, enviarArquivo, imagemComAcesso } from './http';

export const motoristas = {
  consultar: (id: string) => chamar<Motorista>(`/v1/motoristas/${id}`),
  corridaAtual: (id: string) => chamar<Corrida>(`/v1/motoristas/${id}/corrida`),
  /** Chamadas que o motorista não assumiu e ainda estão livres (valem 5 min). */
  pendencias: (id: string) => chamar<Corrida[]>(`/v1/motoristas/${id}/pendencias`),
  /** Liga a bandeira: abre a corrida com o passageiro já no carro. */
  abrirCorrida: (id: string, pedido: PedidoCorridaDaRua) => enviar<Corrida>(`/v1/motoristas/${id}/corridas`, pedido),
  metas: (id: string) => chamar<Metas>(`/v1/motoristas/${id}/metas`),
  carteira: (id: string) => chamar<Carteira>(`/v1/motoristas/${id}/carteira`),
  recarregarCreditos: (id: string, valor: number) => enviar<Carteira>(`/v1/motoristas/${id}/carteira/recarga`, { valor }),
  definirOnline: (id: string, online: boolean, posicao: Ponto) => enviar(`/v1/motoristas/${id}/online`, { online, posicao }),
  /** Posição do GPS enquanto online (o passageiro vê o carro chegando). */
  enviarLocalizacao: (id: string, posicao: Ponto) => chamar<void>(`/v1/motoristas/${id}/localizacao`, { method: 'POST', body: posicao }),
  /** CPF, veículo e CNH. Mudar algo de quem já foi aprovado volta para a análise. */
  atualizarCadastro: (id: string, dados: DadosCadastro) => chamar<Motorista>(`/v1/motoristas/${id}/cadastro`, { method: 'PUT', body: dados }),
  /** Foto do rosto, para o <Image> (versao muda depois de trocar a foto). */
  fotoPerfil: (id: string, versao = 0) => imagemComAcesso(`/v1/motoristas/${id}/foto-perfil?v=${versao}`),
  /** Foto da CNH, do CRLV ou do perfil (JPEG ou PNG, até 5 MB). */
  enviarFoto: (id: string, foto: FotoDocumento, imagem: Blob) => enviarArquivo<Motorista>(`/v1/motoristas/${id}/documentos/${foto}`, imagem),
  definirChavePix: (id: string, chave: string) => enviar<{ chavePix: string }>(`/v1/motoristas/${id}/pix`, { chave }),
};
