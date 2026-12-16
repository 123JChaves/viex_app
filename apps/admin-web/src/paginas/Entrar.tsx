import { FormEvent, useState } from 'react';
import { acesso } from '@viex/api';

import { useSessao } from '../sessao';

const base = import.meta.env.BASE_URL;

/** Login do painel: telefone e senha do admin. */
export function Entrar() {
  const { entrou } = useSessao();
  const [telefone, setTelefone] = useState('');
  const [senha, setSenha] = useState('');
  const [erro, setErro] = useState<string | null>(null);
  const [ocupado, setOcupado] = useState(false);
  // Muda a cada erro para a caixa tremer de novo.
  const [tremor, setTremor] = useState(0);

  async function enviar(evento: FormEvent) {
    evento.preventDefault();
    setErro(null);
    setOcupado(true);
    try {
      const login = await acesso.entrar('admin', telefone, senha);
      if (login) entrou(login);
    } catch (err) {
      setErro((err as Error).message || 'Não foi possível falar com o servidor.');
      setTremor((anterior) => anterior + 1);
    } finally {
      setOcupado(false);
    }
  }

  return (
    <div className="entrar">
      <div className="entrar-fundo" aria-hidden="true">
        <span className="mancha mancha-1" />
        <span className="mancha mancha-2" />
        <span className="mancha mancha-3" />
        <svg className="entrar-linhas" viewBox="0 0 1200 800" preserveAspectRatio="xMidYMid slice">
          {Array.from({ length: 9 }, (_, indice) => (
            <path key={indice} d={`M-50 ${160 + indice * 70} C 300 ${80 + indice * 70}, 700 ${260 + indice * 70}, 1250 ${140 + indice * 70}`} style={{ animationDelay: `${indice * -1.6}s` }} />
          ))}
        </svg>
        <span className="entrar-pontos" />
      </div>

      <form key={tremor} className={`entrar-caixa${tremor ? ' tremer' : ''}`} onSubmit={enviar}>
        <div className="entrar-marca">
          <img src={`${base}marca-viex.png`} alt="VIEX" />
        </div>
        <h1>Painel VIEX</h1>
        <p className="entrar-sub">Entre com o telefone e a senha do administrador.</p>

        <label className="entrar-campo">
          <input type="tel" autoComplete="username" placeholder=" " value={telefone} onChange={(evento) => setTelefone(evento.target.value)} required />
          <span>Telefone</span>
        </label>
        <label className="entrar-campo">
          <input type="password" autoComplete="current-password" placeholder=" " value={senha} onChange={(evento) => setSenha(evento.target.value)} required />
          <span>Senha</span>
        </label>

        {erro && <p className="entrar-erro" role="alert">{erro}</p>}

        <button className="entrar-botao" type="submit" disabled={ocupado}>
          {ocupado ? <span className="girando" aria-label="Entrando" /> : 'Entrar'}
        </button>
        <p className="entrar-rodape">Campo Mourão · Paraná</p>
      </form>
    </div>
  );
}
