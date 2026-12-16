import { useCorridasAdmin } from '@viex/casos-admin';
import {
  CATEGORIAS, nomeCategoria, nomeFormaPagamento, reais, textoStatus, tomDoStatus,
  type Categoria, type FormaPagamento, type StatusCorrida,
} from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

const STATUS = Object.keys(textoStatus) as StatusCorrida[];
const FORMAS = Object.keys(nomeFormaPagamento) as FormaPagamento[];
const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const km = (metros: number) => `${(metros / 1000).toFixed(1).replace('.', ',')} km`;

export function Corridas() {
  const corridas = useCorridasAdmin();

  return (
    <>
      <Cabecalho sobretitulo="Últimas 50" titulo="Corridas" atualizadoEm={corridas.atualizadoEm} />
      <Erro mensagem={corridas.erro} />

      <div className="barra-ferramentas">
        <div className="filtros">
          <label>Situação
            <select value={corridas.filtros.status} onChange={(evento) => corridas.filtrar({ status: evento.target.value as StatusCorrida | '' })}>
              <option value="">Todas</option>
              {STATUS.map((status) => <option key={status} value={status}>{textoStatus[status]}</option>)}
            </select>
          </label>
          <label>Categoria
            <select value={corridas.filtros.categoria} onChange={(evento) => corridas.filtrar({ categoria: evento.target.value as Categoria | '' })}>
              <option value="">Todas</option>
              {CATEGORIAS.map((categoria) => <option key={categoria} value={categoria}>{nomeCategoria(categoria)}</option>)}
            </select>
          </label>
          <label>Pagamento
            <select value={corridas.filtros.forma} onChange={(evento) => corridas.filtrar({ forma: evento.target.value as FormaPagamento | '' })}>
              <option value="">Todos</option>
              {FORMAS.map((forma) => <option key={forma} value={forma}>{nomeFormaPagamento[forma]}</option>)}
            </select>
          </label>
        </div>
        <div className="totais">
          <span><small>Finalizadas</small><strong>{corridas.totais.finalizadas}</strong></span>
          <span><small>Valor</small><strong>{reais(corridas.totais.valor)}</strong></span>
          <span><small>Taxas VIEX</small><strong>{reais(corridas.totais.taxas)}</strong></span>
        </div>
      </div>

      <div className="bloco bloco-tabela">
        {corridas.lista.length === 0 ? <Vazio>{corridas.carregado ? 'Nenhuma corrida neste filtro.' : 'Carregando…'}</Vazio> : (
          <table>
            <thead>
              <tr>
                <th>Quando</th>
                <th>Categoria</th>
                <th>Situação</th>
                <th>Pagamento</th>
                <th className="num">Distância</th>
                <th className="num">Valor</th>
                <th className="num">Taxa VIEX</th>
                <th className="num">Nota</th>
              </tr>
            </thead>
            <tbody>
              {corridas.lista.map((corrida) => (
                <tr key={corrida.id}>
                  <td>
                    <strong>{hora(corrida.criadaEm)}</strong>
                    <small>{new Date(corrida.criadaEm).toLocaleDateString('pt-BR')}</small>
                  </td>
                  <td>{nomeCategoria(corrida.categoria)}</td>
                  <td><Selo texto={textoStatus[corrida.status]} tom={tomDoStatus(corrida.status)} /></td>
                  <td>{nomeFormaPagamento[corrida.formaPagamento]}</td>
                  <td className="num">{km(corrida.distanciaM)}</td>
                  <td className="num"><strong>{reais(corrida.preco)}</strong></td>
                  <td className="num suave">{reais(corrida.taxa)}</td>
                  <td className="num">{corrida.nota ? `${corrida.nota} ★` : '–'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}
