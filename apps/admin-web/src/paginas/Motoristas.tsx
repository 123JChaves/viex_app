import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { FILTROS_MOTORISTAS, useMotoristasAdmin, type FiltroMotoristas } from '@viex/casos-admin';
import { motoristaBloqueado, nomeCategoria, podeAprovar, PONTUACAO_MINIMA, reais, situacaoDoMotorista, textoDaNota } from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';
import { CelulaDocumentos, ConferirCadastro } from './ConferirCadastro';

export function Motoristas() {
  // O filtro fica na URL para a visão geral poder abrir "Para aprovar" direto.
  const [params, setParams] = useSearchParams();
  const motoristas = useMotoristasAdmin((params.get('filtro') as FiltroMotoristas) || 'todos');
  const [conferindoId, setConferindoId] = useState<string | null>(null);
  const conferindo = motoristas.lista.find((motorista) => motorista.id === conferindoId);

  const escolher = (filtro: FiltroMotoristas) => {
    motoristas.setFiltro(filtro);
    setParams(filtro === 'todos' ? {} : { filtro });
  };

  return (
    <>
      <Cabecalho sobretitulo="Cadastro e aprovação" titulo="Motoristas" atualizadoEm={motoristas.atualizadoEm} />
      <Erro mensagem={motoristas.erro} />

      <div className="barra-ferramentas">
        <div className="abas" role="tablist">
          {FILTROS_MOTORISTAS.map((opcao) => (
            <button key={opcao.filtro} role="tab" aria-selected={motoristas.filtro === opcao.filtro}
              className={motoristas.filtro === opcao.filtro ? 'aba ativa' : 'aba'} onClick={() => escolher(opcao.filtro)}>
              {opcao.nome}
              {motoristas.carregado && <span className="aba-n">{motoristas.quantos(opcao.filtro)}</span>}
            </button>
          ))}
        </div>
        <input className="busca" type="search" placeholder="Buscar por nome" value={motoristas.busca}
          onChange={(evento) => motoristas.setBusca(evento.target.value)} aria-label="Buscar motorista por nome" />
      </div>

      <div className="bloco bloco-tabela">
        {motoristas.lista.length === 0 ? <Vazio>{motoristas.carregado ? 'Nenhum motorista neste filtro.' : 'Carregando…'}</Vazio> : (
          <table>
            <thead>
              <tr>
                <th>Motorista</th>
                <th>Categoria</th>
                <th>Situação</th>
                <th>Documentos</th>
                <th className="num">Avaliação</th>
                <th className="num">Pontuação</th>
                <th className="num">Créditos</th>
                <th>Chave Pix</th>
                <th className="acoes">Ações</th>
              </tr>
            </thead>
            <tbody>
              {motoristas.lista.map((motorista) => {
                const situacao = situacaoDoMotorista(motorista);
                return (
                  <tr key={motorista.id}>
                    <td>
                      <strong>{motorista.nome}</strong>
                      <small>desde {new Date(motorista.criadoEm).toLocaleDateString('pt-BR')}</small>
                    </td>
                    <td>{nomeCategoria(motorista.categoria)}</td>
                    <td><Selo texto={situacao.texto} tom={situacao.tom} /></td>
                    <td><CelulaDocumentos motorista={motorista} aoConferir={() => setConferindoId(motorista.id)} /></td>
                    <td className="num">{textoDaNota(motorista.metas)}</td>
                    <td className={motoristaBloqueado(motorista.metas) ? 'num texto-alerta' : 'num'}>{motorista.metas.pontuacao}</td>
                    <td className={motorista.metas.saldoCreditos <= 0 ? 'num texto-alerta' : 'num'}>{reais(motorista.metas.saldoCreditos)}</td>
                    <td className="suave chave" title={motorista.chavePix || undefined}>{motorista.chavePix || 'não cadastrada'}</td>
                    <td className="acoes">
                      {motorista.aprovado ? (
                        <button className="botao botao-pequeno botao-perigo" disabled={motoristas.emAcao === motorista.id} onClick={() => motoristas.suspender(motorista.id)}>Suspender</button>
                      ) : (
                        <button className="botao botao-pequeno" disabled={motoristas.emAcao === motorista.id || !podeAprovar(motorista)}
                          title={podeAprovar(motorista) ? undefined : 'Cadastro incompleto'} onClick={() => motoristas.aprovar(motorista.id)}>Aprovar</button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        )}
      </div>
      {conferindo && (
        <ConferirCadastro motorista={conferindo} ocupado={motoristas.emAcao === conferindo.id} aoFechar={() => setConferindoId(null)}
          aoAprovar={async () => {
            await motoristas.aprovar(conferindo.id);
            setConferindoId(null);
          }} />
      )}
      <p className="nota">Sem créditos o motorista não recebe corridas. Abaixo de {PONTUACAO_MINIMA} pontos o app dele é bloqueado.</p>
    </>
  );
}
