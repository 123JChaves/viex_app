import { useCorridasAdmin } from '@viex/casos-admin';
import {
  CATEGORIAS, nomeCategoria, nomeFormaPagamento, reais, textoStatus, tomDoStatus,
  type Categoria, type FormaPagamento, type StatusCorrida,
} from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

const STATUS = Object.keys(textoStatus) as StatusCorrida[];
const FORMAS = Object.keys(nomeFormaPagamento) as FormaPagamento[];
const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const km = (m: number) => `${(m / 1000).toFixed(1).replace('.', ',')} km`;

export function Corridas() {
  const c = useCorridasAdmin();

  return (
    <>
      <Cabecalho sobretitulo="Últimas 50" titulo="Corridas" atualizadoEm={c.atualizadoEm} />
      <Erro mensagem={c.erro} />

      <div className="barra-ferramentas">
        <div className="filtros">
          <label>Situação
            <select value={c.filtros.status} onChange={(e) => c.filtrar({ status: e.target.value as StatusCorrida | '' })}>
              <option value="">Todas</option>
              {STATUS.map((s) => <option key={s} value={s}>{textoStatus[s]}</option>)}
            </select>
          </label>
          <label>Categoria
            <select value={c.filtros.categoria} onChange={(e) => c.filtrar({ categoria: e.target.value as Categoria | '' })}>
              <option value="">Todas</option>
              {CATEGORIAS.map((x) => <option key={x} value={x}>{nomeCategoria(x)}</option>)}
            </select>
          </label>
          <label>Pagamento
            <select value={c.filtros.forma} onChange={(e) => c.filtrar({ forma: e.target.value as FormaPagamento | '' })}>
              <option value="">Todos</option>
              {FORMAS.map((f) => <option key={f} value={f}>{nomeFormaPagamento[f]}</option>)}
            </select>
          </label>
        </div>
        <div className="totais">
          <span><small>Finalizadas</small><strong>{c.totais.finalizadas}</strong></span>
          <span><small>Valor</small><strong>{reais(c.totais.valor)}</strong></span>
          <span><small>Taxas VIEX</small><strong>{reais(c.totais.taxas)}</strong></span>
        </div>
      </div>

      <div className="bloco bloco-tabela">
        {c.lista.length === 0 ? <Vazio>{c.carregado ? 'Nenhuma corrida neste filtro.' : 'Carregando…'}</Vazio> : (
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
              {c.lista.map((x) => (
                <tr key={x.id}>
                  <td>
                    <strong>{hora(x.criadaEm)}</strong>
                    <small>{new Date(x.criadaEm).toLocaleDateString('pt-BR')}</small>
                  </td>
                  <td>{nomeCategoria(x.categoria)}</td>
                  <td><Selo texto={textoStatus[x.status]} tom={tomDoStatus(x.status)} /></td>
                  <td>{nomeFormaPagamento[x.formaPagamento]}</td>
                  <td className="num">{km(x.distanciaM)}</td>
                  <td className="num"><strong>{reais(x.preco)}</strong></td>
                  <td className="num suave">{reais(x.taxa)}</td>
                  <td className="num">{x.nota ? `${x.nota} ★` : '–'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}
