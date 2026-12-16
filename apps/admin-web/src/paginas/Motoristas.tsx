import { useSearchParams } from 'react-router';
import { FILTROS_MOTORISTAS, useMotoristasAdmin, type FiltroMotoristas } from '@viex/casos-admin';
import { motoristaBloqueado, nomeCategoria, PONTUACAO_MINIMA, reais, situacaoDoMotorista, textoDaNota } from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

export function Motoristas() {
  // O filtro fica na URL para a visão geral poder abrir "Para aprovar" direto.
  const [params, setParams] = useSearchParams();
  const m = useMotoristasAdmin((params.get('filtro') as FiltroMotoristas) || 'todos');

  const escolher = (f: FiltroMotoristas) => {
    m.setFiltro(f);
    setParams(f === 'todos' ? {} : { filtro: f });
  };

  return (
    <>
      <Cabecalho sobretitulo="Cadastro e aprovação" titulo="Motoristas" atualizadoEm={m.atualizadoEm} />
      <Erro mensagem={m.erro} />

      <div className="barra-ferramentas">
        <div className="abas" role="tablist">
          {FILTROS_MOTORISTAS.map((f) => (
            <button key={f.filtro} role="tab" aria-selected={m.filtro === f.filtro}
              className={m.filtro === f.filtro ? 'aba ativa' : 'aba'} onClick={() => escolher(f.filtro)}>
              {f.nome}
              {m.carregado && <span className="aba-n">{m.quantos(f.filtro)}</span>}
            </button>
          ))}
        </div>
        <input className="busca" type="search" placeholder="Buscar por nome" value={m.busca}
          onChange={(e) => m.setBusca(e.target.value)} aria-label="Buscar motorista por nome" />
      </div>

      <div className="bloco bloco-tabela">
        {m.lista.length === 0 ? <Vazio>{m.carregado ? 'Nenhum motorista neste filtro.' : 'Carregando…'}</Vazio> : (
          <table>
            <thead>
              <tr>
                <th>Motorista</th>
                <th>Categoria</th>
                <th>Situação</th>
                <th className="num">Avaliação</th>
                <th className="num">Pontuação</th>
                <th className="num">Créditos</th>
                <th>Chave Pix</th>
                <th className="acoes">Ações</th>
              </tr>
            </thead>
            <tbody>
              {m.lista.map((x) => {
                const s = situacaoDoMotorista(x);
                return (
                  <tr key={x.id}>
                    <td>
                      <strong>{x.nome}</strong>
                      <small>desde {new Date(x.criadoEm).toLocaleDateString('pt-BR')}</small>
                    </td>
                    <td>{nomeCategoria(x.categoria)}</td>
                    <td><Selo texto={s.texto} tom={s.tom} /></td>
                    <td className="num">{textoDaNota(x.metas)}</td>
                    <td className={motoristaBloqueado(x.metas) ? 'num texto-alerta' : 'num'}>{x.metas.pontuacao}</td>
                    <td className={x.metas.saldoCreditos <= 0 ? 'num texto-alerta' : 'num'}>{reais(x.metas.saldoCreditos)}</td>
                    <td className="suave chave" title={x.chavePix || undefined}>{x.chavePix || 'não cadastrada'}</td>
                    <td className="acoes">
                      {x.aprovado ? (
                        <button className="botao botao-pequeno botao-perigo" disabled={m.emAcao === x.id} onClick={() => m.suspender(x.id)}>Suspender</button>
                      ) : (
                        <button className="botao botao-pequeno" disabled={m.emAcao === x.id} onClick={() => m.aprovar(x.id)}>Aprovar</button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        )}
      </div>
      <p className="nota">Sem créditos o motorista não recebe corridas. Abaixo de {PONTUACAO_MINIMA} pontos o app dele é bloqueado.</p>
    </>
  );
}
