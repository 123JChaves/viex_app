import { useState, type FormEvent } from 'react';
import { Link } from 'react-router';
import { useEmpresasAdmin, useResumoEmpresas } from '@viex/casos-admin';
import { cnpjValido, cpfValido, formatarCnpj, formatarCpf, reais, type DadosDoVinculo, type NovoFuncionario as Novo } from '@viex/dominio';

import { Cabecalho, Erro, Selo, Vazio } from '../componentes';

/** Empresas clientes e os funcionários delas (os que podem pedir corrida faturada). */
export function Empresas() {
  const tela = useEmpresasAdmin();
  const mes = useResumoEmpresas();
  return (
    <>
      <Cabecalho sobretitulo="Clientes corporativos" titulo="Empresas" />
      <Erro mensagem={tela.erro} />

      <div className="grade-empresas">
        <section className="secao">
          <div className="secao-topo"><h2>Cadastro</h2></div>
          <NovaEmpresa cadastrar={tela.cadastrarEmpresa} ocupado={tela.ocupado} />
          <div className="tabela-caixa">
            {tela.lista.length === 0 ? <Vazio>{tela.carregado ? 'Nenhuma empresa cadastrada.' : 'Carregando…'}</Vazio> : (
              <table>
                <thead><tr><th>Empresa</th><th>Corridas no mês</th><th>Situação</th><th className="acoes">Ações</th></tr></thead>
                <tbody>
                  {tela.lista.map((empresa) => (
                    <tr key={empresa.id} className={tela.empresa?.id === empresa.id ? 'linha-escolhida' : undefined}>
                      <td>
                        <button className="link-linha" type="button" onClick={() => tela.escolher(empresa.id)}>
                          <strong>{empresa.nome}</strong>
                          <small>{empresa.cnpj}</small>
                        </button>
                      </td>
                      <td>
                        <Link className="link-texto" to={`/empresas/${empresa.id}/corridas`}>
                          {mes.porEmpresa.get(empresa.id)?.corridas ?? 0} corridas
                        </Link>
                        <small>{reais(mes.porEmpresa.get(empresa.id)?.valor ?? 0)}</small>
                      </td>
                      <td><Selo texto={empresa.ativa ? 'Ativa' : 'Desativada'} tom={empresa.ativa ? 'sucesso' : 'alerta'} /></td>
                      <td className="acoes">
                        <button className={empresa.ativa ? 'botao botao-pequeno botao-perigo' : 'botao botao-pequeno'} type="button"
                          disabled={tela.ocupado} onClick={() => tela.alternarAtiva(empresa.id, empresa.ativa)}>
                          {empresa.ativa ? 'Desativar' : 'Ativar'}
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </section>

        <section className="secao">
          <div className="secao-topo">
            <h2>{tela.empresa ? `Funcionários · ${tela.empresa.nome}` : 'Funcionários'}</h2>
          </div>
          {!tela.empresa ? <div className="bloco"><Vazio>Escolha uma empresa na lista para ver e cadastrar os funcionários.</Vazio></div> : (
            <>
              {!tela.empresa.ativa && <p className="nota">Empresa desativada: os funcionários não podem pedir corrida faturada.</p>}
              <NovoFuncionario cadastrar={tela.cadastrarFuncionario} vincular={tela.vincularPorCpf} ocupado={tela.ocupado} />
              <div className="tabela-caixa">
                {!tela.funcionarios || tela.funcionarios.length === 0 ? (
                  <Vazio>{tela.funcionarios ? 'Nenhum funcionário nesta empresa.' : 'Carregando…'}</Vazio>
                ) : (
                  <table>
                    <thead><tr><th>Funcionário</th><th>Matrícula</th><th>CPF</th><th className="acoes">Ações</th></tr></thead>
                    <tbody>
                      {tela.funcionarios.map((funcionario) => (
                        <tr key={funcionario.vinculoId}>
                          <td>
                            <strong>{funcionario.nome || '—'}</strong>
                            <small>{funcionario.telefone}</small>
                          </td>
                          <td>
                            {funcionario.matricula || <span className="suave">—</span>}
                            {funcionario.centroCusto && <small>{funcionario.centroCusto}</small>}
                          </td>
                          <td>
                            <span className="suave">{funcionario.cpf}</span>
                            <small>desde {new Date(funcionario.desde).toLocaleDateString('pt-BR')}</small>
                          </td>
                          <td className="acoes">
                            <button className="botao botao-pequeno botao-perigo" type="button" disabled={tela.ocupado}
                              onClick={() => tela.desligar(funcionario.vinculoId)}>Desligar</button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>
            </>
          )}
        </section>
      </div>
      <p className="nota">
        Todo passageiro nasce comum; só o admin liga alguém a uma empresa. A ligação fica separada do cadastro pessoal
        e, ao desligar, vai para o histórico. Só funcionário de empresa ativa pede corrida faturada.
      </p>
    </>
  );
}

function NovaEmpresa({ cadastrar, ocupado }: { cadastrar: (nome: string, cnpj: string) => Promise<boolean>; ocupado: boolean }) {
  const [nome, setNome] = useState('');
  const [cnpj, setCnpj] = useState('');
  const [aviso, setAviso] = useState<string | null>(null);

  async function enviar(evento: FormEvent) {
    evento.preventDefault();
    setAviso(null);
    if (!nome.trim()) return setAviso('Informe o nome da empresa.');
    if (!cnpjValido(cnpj)) return setAviso('CNPJ inválido: confira os 14 caracteres.');
    if (await cadastrar(nome, cnpj)) {
      setNome('');
      setCnpj('');
    }
  }

  return (
    <form className="bloco formulario" onSubmit={enviar}>
      <strong>Nova empresa</strong>
      <div className="campos">
        <label>Nome<input value={nome} onChange={(evento) => setNome(evento.target.value)} maxLength={120} placeholder="Razão social ou nome fantasia" /></label>
        <label>CNPJ<input value={cnpj} onChange={(evento) => setCnpj(formatarCnpj(evento.target.value))} placeholder="00.000.000/0000-00" /></label>
      </div>
      {aviso && <p className="aviso">{aviso}</p>}
      <div><button className="botao botao-pequeno" type="submit" disabled={ocupado}>Cadastrar empresa</button></div>
    </form>
  );
}

function NovoFuncionario({ cadastrar, vincular, ocupado }: {
  cadastrar: (novoFuncionario: Novo) => Promise<boolean>;
  vincular: (cpf: string, dados: DadosDoVinculo) => Promise<boolean>;
  ocupado: boolean;
}) {
  const [modo, setModo] = useState<'novo' | 'existente'>('novo');
  const [nome, setNome] = useState('');
  const [telefone, setTelefone] = useState('');
  const [cpf, setCpf] = useState('');
  const [senha, setSenha] = useState('');
  const [matricula, setMatricula] = useState('');
  const [centroCusto, setCentroCusto] = useState('');
  const [aviso, setAviso] = useState<string | null>(null);

  async function enviar(evento: FormEvent) {
    evento.preventDefault();
    setAviso(null);
    if (!cpfValido(cpf)) return setAviso('CPF inválido: confira os 11 números.');
    const dados = { matricula, centroCusto };
    const limpar = () => { setNome(''); setTelefone(''); setCpf(''); setSenha(''); setMatricula(''); setCentroCusto(''); };
    if (modo === 'existente') {
      if (await vincular(cpf, dados)) limpar();
      return;
    }
    if (!nome.trim()) return setAviso('Informe o nome.');
    if (telefone.replace(/\D/g, '').length < 10) return setAviso('Informe o telefone com DDD.');
    if (senha.length < 6) return setAviso('A senha precisa ter pelo menos 6 caracteres.');
    if (await cadastrar({ nome, telefone, cpf, senha, ...dados })) limpar();
  }

  return (
    <form className="bloco formulario" onSubmit={enviar}>
      <div className="abas" role="tablist">
        <button type="button" role="tab" aria-selected={modo === 'novo'} className={modo === 'novo' ? 'aba ativa' : 'aba'}
          onClick={() => setModo('novo')}>Funcionário novo</button>
        <button type="button" role="tab" aria-selected={modo === 'existente'} className={modo === 'existente' ? 'aba ativa' : 'aba'}
          onClick={() => setModo('existente')}>Já é passageiro</button>
      </div>
      <div className="campos">
        {modo === 'novo' && <label>Nome<input value={nome} onChange={(evento) => setNome(evento.target.value)} maxLength={80} /></label>}
        {modo === 'novo' && <label>Telefone<input value={telefone} onChange={(evento) => setTelefone(evento.target.value)} inputMode="tel" placeholder="DDD + número" /></label>}
        <label>CPF<input value={cpf} onChange={(evento) => setCpf(formatarCpf(evento.target.value))} inputMode="numeric" placeholder="000.000.000-00" /></label>
        {modo === 'novo' && <label>Senha inicial<input type="password" value={senha} onChange={(evento) => setSenha(evento.target.value)} placeholder="mínimo 6" autoComplete="new-password" /></label>}
        <label>Matrícula<input value={matricula} onChange={(evento) => setMatricula(evento.target.value)} maxLength={40} placeholder="opcional" /></label>
        <label>Centro de custo<input value={centroCusto} onChange={(evento) => setCentroCusto(evento.target.value)} maxLength={60} placeholder="opcional" /></label>
      </div>
      {modo === 'existente' && <p className="nota">Liga à empresa o passageiro que já tem conta no app, pelo CPF dele.</p>}
      {aviso && <p className="aviso">{aviso}</p>}
      <div><button className="botao botao-pequeno" type="submit" disabled={ocupado}>{modo === 'novo' ? 'Cadastrar funcionário' : 'Ligar à empresa'}</button></div>
    </form>
  );
}
