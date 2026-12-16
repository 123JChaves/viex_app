import { Link, useParams } from 'react-router';
import { useRelatorioEmpresa } from '@viex/casos-admin';
import { nomeCategoria, reais, textoStatus, tomDoStatus, type Ponto } from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

const data = (iso: string) => new Date(iso).toLocaleDateString('pt-BR');
const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const coordenadas = (p: Ponto) => `${p.lat.toFixed(5)}, ${p.lng.toFixed(5)}`;

/** Corridas faturadas de uma empresa: filtro por período e por funcionário. */
export function EmpresaCorridas() {
  const { id = '' } = useParams();
  const r = useRelatorioEmpresa(id);
  const rel = r.relatorio;

  return (
    <>
      <Cabecalho sobretitulo="Empresas · corridas faturadas" titulo={rel?.empresa.nome ?? 'Corridas da empresa'}>
        <Link className="botao botao-pequeno botao-secundario" to="/empresas">Voltar para empresas</Link>
      </Cabecalho>
      <Erro mensagem={r.erro} />

      <div className="barra-ferramentas">
        <div className="filtros">
          <label>De
            <input type="date" value={r.periodo.de} max={r.periodo.ate} onChange={(e) => r.mudarPeriodo({ de: e.target.value })} />
          </label>
          <label>Até
            <input type="date" value={r.periodo.ate} min={r.periodo.de} onChange={(e) => r.mudarPeriodo({ ate: e.target.value })} />
          </label>
          <label>Funcionário
            <select value={r.funcionario} onChange={(e) => r.setFuncionario(e.target.value)}>
              <option value="">Todos</option>
              {rel?.porFuncionario.map((f) => <option key={f.id} value={f.id}>{f.nome || 'Sem nome'}</option>)}
            </select>
          </label>
        </div>
        <div className="totais">
          <span><small>Corridas</small><strong>{rel?.totais.corridas ?? 0}</strong></span>
          <span><small>Finalizadas</small><strong>{rel?.totais.finalizadas ?? 0}</strong></span>
          <span><small>Canceladas</small><strong>{rel?.totais.canceladas ?? 0}</strong></span>
          <span><small>Valor a faturar</small><strong>{reais(rel?.totais.valor ?? 0)}</strong></span>
        </div>
      </div>

      {rel && rel.porFuncionario.length > 1 && !r.funcionario && (
        <section className="secao">
          <div className="secao-topo"><h2>Por funcionário</h2></div>
          <div className="bloco bloco-tabela">
            <table>
              <thead>
                <tr><th>Funcionário</th><th className="num">Corridas</th><th className="num">Finalizadas</th><th className="num">Valor</th></tr>
              </thead>
              <tbody>
                {rel.porFuncionario.map((f) => (
                  <tr key={f.id}>
                    <td>
                      <button className="link-linha" type="button" onClick={() => r.setFuncionario(f.id)}>
                        <strong>{f.nome || 'Sem nome'}</strong>
                      </button>
                    </td>
                    <td className="num">{f.corridas}</td>
                    <td className="num">{f.finalizadas}</td>
                    <td className="num"><strong>{reais(f.valor)}</strong></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      <section className="secao">
        <div className="secao-topo"><h2>Corridas</h2></div>
        <div className="bloco bloco-tabela">
          {!rel || rel.corridas.length === 0 ? <Vazio>{r.carregado ? 'Nenhuma corrida neste período.' : 'Carregando…'}</Vazio> : (
            <table>
              <thead>
                <tr>
                  <th>Quando</th>
                  <th>Funcionário</th>
                  <th>Embarque</th>
                  <th>Destino</th>
                  <th>Categoria</th>
                  <th>Situação</th>
                  <th className="num">Valor</th>
                </tr>
              </thead>
              <tbody>
                {rel.corridas.map((c) => (
                  <tr key={c.id}>
                    <td><strong>{data(c.criadaEm)}</strong><small>{hora(c.criadaEm)}</small></td>
                    <td>{c.funcionario || <span className="suave">—</span>}</td>
                    <td className="endereco">{c.enderecoOrigem || <span className="suave">{coordenadas(c.origem)}</span>}</td>
                    <td className="endereco">{c.enderecoDestino || <span className="suave">{coordenadas(c.destino)}</span>}</td>
                    <td>{nomeCategoria(c.categoria)}</td>
                    <td><Selo texto={textoStatus[c.status]} tom={tomDoStatus(c.status)} /></td>
                    <td className="num"><strong>{reais(c.preco)}</strong></td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </section>
      <p className="nota">O valor a faturar soma só as corridas finalizadas. Corridas de quem já foi desligado continuam aparecendo no período.</p>
    </>
  );
}
