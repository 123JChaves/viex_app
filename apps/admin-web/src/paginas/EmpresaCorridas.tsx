import { Link, useParams } from 'react-router';
import { useRelatorioEmpresa } from '@viex/casos-admin';
import { nomeCategoria, reais, textoStatus, tomDoStatus, type Ponto } from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

const data = (iso: string) => new Date(iso).toLocaleDateString('pt-BR');
const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const coordenadas = (ponto: Ponto) => `${ponto.lat.toFixed(5)}, ${ponto.lng.toFixed(5)}`;

/** Corridas faturadas de uma empresa: filtro por período e por funcionário. */
export function EmpresaCorridas() {
  const { id = '' } = useParams();
  const pagina = useRelatorioEmpresa(id);
  const relatorio = pagina.relatorio;

  return (
    <>
      <Cabecalho sobretitulo="Empresas · corridas faturadas" titulo={relatorio?.empresa.nome ?? 'Corridas da empresa'}>
        <Link className="botao botao-pequeno botao-secundario" to="/empresas">Voltar para empresas</Link>
      </Cabecalho>
      <Erro mensagem={pagina.erro} />

      <div className="barra-ferramentas">
        <div className="filtros">
          <label>De
            <input type="date" value={pagina.periodo.de} max={pagina.periodo.ate} onChange={(evento) => pagina.mudarPeriodo({ de: evento.target.value })} />
          </label>
          <label>Até
            <input type="date" value={pagina.periodo.ate} min={pagina.periodo.de} onChange={(evento) => pagina.mudarPeriodo({ ate: evento.target.value })} />
          </label>
          <label>Funcionário
            <select value={pagina.funcionario} onChange={(evento) => pagina.setFuncionario(evento.target.value)}>
              <option value="">Todos</option>
              {relatorio?.porFuncionario.map((funcionario) => <option key={funcionario.id} value={funcionario.id}>{funcionario.nome || 'Sem nome'}</option>)}
            </select>
          </label>
        </div>
        <div className="totais">
          <span><small>Corridas</small><strong>{relatorio?.totais.corridas ?? 0}</strong></span>
          <span><small>Finalizadas</small><strong>{relatorio?.totais.finalizadas ?? 0}</strong></span>
          <span><small>Canceladas</small><strong>{relatorio?.totais.canceladas ?? 0}</strong></span>
          <span><small>Valor a faturar</small><strong>{reais(relatorio?.totais.valor ?? 0)}</strong></span>
        </div>
      </div>

      {relatorio && relatorio.porFuncionario.length > 1 && !pagina.funcionario && (
        <section className="secao">
          <div className="secao-topo"><h2>Por funcionário</h2></div>
          <div className="bloco bloco-tabela">
            <table>
              <thead>
                <tr><th>Funcionário</th><th className="num">Corridas</th><th className="num">Finalizadas</th><th className="num">Valor</th></tr>
              </thead>
              <tbody>
                {relatorio.porFuncionario.map((funcionario) => (
                  <tr key={funcionario.id}>
                    <td>
                      <button className="link-linha" type="button" onClick={() => pagina.setFuncionario(funcionario.id)}>
                        <strong>{funcionario.nome || 'Sem nome'}</strong>
                      </button>
                    </td>
                    <td className="num">{funcionario.corridas}</td>
                    <td className="num">{funcionario.finalizadas}</td>
                    <td className="num"><strong>{reais(funcionario.valor)}</strong></td>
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
          {!relatorio || relatorio.corridas.length === 0 ? <Vazio>{pagina.carregado ? 'Nenhuma corrida neste período.' : 'Carregando…'}</Vazio> : (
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
                {relatorio.corridas.map((corrida) => (
                  <tr key={corrida.id}>
                    <td><strong>{data(corrida.criadaEm)}</strong><small>{hora(corrida.criadaEm)}</small></td>
                    <td>{corrida.funcionario || <span className="suave">—</span>}</td>
                    <td className="endereco">{corrida.enderecoOrigem || <span className="suave">{coordenadas(corrida.origem)}</span>}</td>
                    <td className="endereco">{corrida.enderecoDestino || <span className="suave">{coordenadas(corrida.destino)}</span>}</td>
                    <td>{nomeCategoria(corrida.categoria)}</td>
                    <td><Selo texto={textoStatus[corrida.status]} tom={tomDoStatus(corrida.status)} /></td>
                    <td className="num"><strong>{reais(corrida.preco)}</strong></td>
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
