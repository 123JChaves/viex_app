import { Link } from 'react-router';
import { useVisaoGeral } from '@viex/casos-admin';
import { nomeCategoria, nomeFormaPagamento, reais, textoStatus, tomDoStatus } from '@viex/dominio';

import { Barras, Cabecalho, Erro, Indicador, Selo, Vazio } from '../componentes';
import { TabelaTarifas } from './TabelaTarifas';

const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const data = (iso: string) => new Date(iso).toLocaleDateString('pt-BR');

export function VisaoGeral() {
  const v = useVisaoGeral();
  const r = v.resumo;
  const valor = (f: (x: NonNullable<typeof r>) => string) => (r ? f(r) : '…');

  return (
    <>
      <Cabecalho sobretitulo="Campo Mourão · PR · hoje" titulo="Visão geral" atualizadoEm={v.atualizadoEm}>
        <label className="cidade">
          Cidade
          <select defaultValue="campo-mourao">
            <option value="campo-mourao">Campo Mourão</option>
          </select>
        </label>
      </Cabecalho>
      <Erro mensagem={v.erro} />

      <section className="indicadores">
        <Indicador rotulo="Corridas hoje" valor={valor((x) => String(x.corridasHoje))} />
        <Indicador rotulo="Motoristas online" valor={valor((x) => String(x.motoristasOnline))} />
        <Indicador rotulo="Faturamento do dia" valor={valor((x) => reais(x.faturamentoHoje))} />
        <Indicador rotulo="Cadastros para aprovar" valor={valor((x) => String(x.aprovacoesPendentes))} destaque />
      </section>

      <section className="secao">
        <div className="secao-topo">
          <h2>Motoristas aguardando aprovação</h2>
          <Link to="/motoristas?filtro=pendentes" className="link">Ver todos</Link>
        </div>
        <div className="tabela-caixa">
          <table className="tabela-escura">
            <thead>
              <tr>
                <th>Motorista</th>
                <th>Categoria</th>
                <th>Cadastrado em</th>
                <th>Documentos</th>
                <th className="acoes">Ação</th>
              </tr>
            </thead>
            <tbody>
              {v.pendentes.map((m) => (
                <tr key={m.id}>
                  <td><strong>{m.nome}</strong></td>
                  <td className={m.categoria === 'premium' ? 'texto-dourado' : undefined}>{nomeCategoria(m.categoria)}</td>
                  <td>{data(m.criadoEm)}</td>
                  <td><Selo texto="Conferir" tom="dourado" /></td>
                  <td className="acoes"><button className="botao botao-pequeno" onClick={() => v.aprovar(m.id)}>Aprovar</button></td>
                </tr>
              ))}
              {v.pendentes.length === 0 && <tr><td colSpan={5} className="suave">Nenhum cadastro pendente.</td></tr>}
            </tbody>
          </table>
        </div>
      </section>

      <section className="secao">
        <div className="secao-topo">
          <h2>Tarifas e repasse por categoria</h2>
          <Link to="/tarifas" className="link">Ver tarifas</Link>
        </div>
        <TabelaTarifas />
      </section>

      <section className="grade-3">
        <div className="bloco">
          <h2>Corridas por forma de pagamento</h2>
          {v.temCorridas
            ? <Barras itens={v.porForma.map((p) => ({ rotulo: nomeFormaPagamento[p.forma], valor: p.quantidade }))} />
            : <Vazio>Nenhuma corrida ainda.</Vazio>}
        </div>
        <div className="bloco">
          <h2>Faturamento por categoria</h2>
          {v.temFinalizadas
            ? <Barras itens={v.porCategoria.map((p) => ({ rotulo: nomeCategoria(p.categoria), valor: p.valor, texto: reais(p.valor) }))} />
            : <Vazio>Nenhuma corrida finalizada ainda.</Vazio>}
        </div>
        <div className="bloco">
          <div className="bloco-topo">
            <h2>Últimas corridas</h2>
            <Link to="/corridas" className="link">Ver todas</Link>
          </div>
          {v.ultimas.length === 0 ? <Vazio>Nenhuma corrida ainda.</Vazio> : (
            <ul className="lista">
              {v.ultimas.map((c) => (
                <li key={c.id}>
                  <div>
                    <strong>{reais(c.preco)}</strong>
                    <small>{nomeCategoria(c.categoria)} · {nomeFormaPagamento[c.formaPagamento]} · {hora(c.criadaEm)}</small>
                  </div>
                  <Selo texto={textoStatus[c.status]} tom={tomDoStatus(c.status)} />
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>
    </>
  );
}
