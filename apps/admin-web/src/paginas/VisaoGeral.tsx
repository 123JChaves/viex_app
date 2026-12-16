import { useState } from 'react';
import { Link } from 'react-router';
import { useVisaoGeral } from '@viex/casos-admin';
import { nomeCategoria, nomeFormaPagamento, podeAprovar, reais, textoStatus, tomDoStatus } from '@viex/dominio';

import { Barras, Cabecalho, Erro, Indicador, Selo, Vazio } from '../componentes';
import { TabelaTarifas } from './TabelaTarifas';
import { CelulaDocumentos, ConferirCadastro } from './ConferirCadastro';

const hora = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const data = (iso: string) => new Date(iso).toLocaleDateString('pt-BR');

export function VisaoGeral() {
  const visao = useVisaoGeral();
  const [conferindoId, setConferindoId] = useState<string | null>(null);
  const [aprovando, setAprovando] = useState(false);
  const conferindo = visao.pendentes.find((motorista) => motorista.id === conferindoId);
  const resumo = visao.resumo;
  const valor = (extrair: (doDia: NonNullable<typeof resumo>) => string) => (resumo ? extrair(resumo) : '…');

  return (
    <>
      <Cabecalho sobretitulo="Campo Mourão · PR · hoje" titulo="Visão geral" atualizadoEm={visao.atualizadoEm}>
        <label className="cidade">
          Cidade
          <select defaultValue="campo-mourao">
            <option value="campo-mourao">Campo Mourão</option>
          </select>
        </label>
      </Cabecalho>
      <Erro mensagem={visao.erro} />

      <section className="indicadores">
        <Indicador rotulo="Corridas hoje" valor={valor((doDia) => String(doDia.corridasHoje))} />
        <Indicador rotulo="Motoristas online" valor={valor((doDia) => String(doDia.motoristasOnline))} />
        <Indicador rotulo="Faturamento do dia" valor={valor((doDia) => reais(doDia.faturamentoHoje))} />
        <Indicador rotulo="Cadastros para aprovar" valor={valor((doDia) => String(doDia.aprovacoesPendentes))} destaque />
      </section>
      {conferindo && (
        <ConferirCadastro motorista={conferindo} ocupado={aprovando} aoFechar={() => setConferindoId(null)}
          aoAprovar={async () => {
            setAprovando(true);
            await visao.aprovar(conferindo.id);
            setAprovando(false);
            setConferindoId(null);
          }} />
      )}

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
              {visao.pendentes.map((motorista) => (
                <tr key={motorista.id}>
                  <td><strong>{motorista.nome}</strong></td>
                  <td className={motorista.categoria === 'premium' ? 'texto-dourado' : undefined}>{nomeCategoria(motorista.categoria)}</td>
                  <td>{data(motorista.criadoEm)}</td>
                  <td><CelulaDocumentos motorista={motorista} aoConferir={() => setConferindoId(motorista.id)} /></td>
                  <td className="acoes">
                    <button className="botao botao-pequeno" disabled={!podeAprovar(motorista)} title={podeAprovar(motorista) ? undefined : 'Cadastro incompleto'}
                      onClick={() => visao.aprovar(motorista.id)}>Aprovar</button>
                  </td>
                </tr>
              ))}
              {visao.pendentes.length === 0 && <tr><td colSpan={5} className="suave">Nenhum cadastro pendente.</td></tr>}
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
          {visao.temCorridas
            ? <Barras itens={visao.porForma.map((item) => ({ rotulo: nomeFormaPagamento[item.forma], valor: item.quantidade }))} />
            : <Vazio>Nenhuma corrida ainda.</Vazio>}
        </div>
        <div className="bloco">
          <h2>Faturamento por categoria</h2>
          {visao.temFinalizadas
            ? <Barras itens={visao.porCategoria.map((item) => ({ rotulo: nomeCategoria(item.categoria), valor: item.valor, texto: reais(item.valor) }))} />
            : <Vazio>Nenhuma corrida finalizada ainda.</Vazio>}
        </div>
        <div className="bloco">
          <div className="bloco-topo">
            <h2>Últimas corridas</h2>
            <Link to="/corridas" className="link">Ver todas</Link>
          </div>
          {visao.ultimas.length === 0 ? <Vazio>Nenhuma corrida ainda.</Vazio> : (
            <ul className="lista">
              {visao.ultimas.map((corrida) => (
                <li key={corrida.id}>
                  <div>
                    <strong>{reais(corrida.preco)}</strong>
                    <small>{nomeCategoria(corrida.categoria)} · {nomeFormaPagamento[corrida.formaPagamento]} · {hora(corrida.criadaEm)}</small>
                  </div>
                  <Selo texto={textoStatus[corrida.status]} tom={tomDoStatus(corrida.status)} />
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>
    </>
  );
}
