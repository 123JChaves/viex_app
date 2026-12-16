import { NavLink, Navigate, Route, Routes } from 'react-router';

import { VisaoGeral } from './paginas/VisaoGeral';
import { Motoristas } from './paginas/Motoristas';
import { Corridas } from './paginas/Corridas';
import { usePendentes } from '@viex/casos-admin';
import { Entrar } from './paginas/Entrar';
import { Tarifas } from './paginas/Tarifas';
import { EmBreve } from './paginas/EmBreve';
import { Empresas } from './paginas/Empresas';
import { EmpresaCorridas } from './paginas/EmpresaCorridas';
import { useSessao } from './sessao';

const base = import.meta.env.BASE_URL;

export function App() {
  const { nome, carregando } = useSessao();
  if (carregando) return null;
  return nome ? <Painel /> : <Entrar />;
}

function Painel() {
  const { sair } = useSessao();
  const pendentes = usePendentes();
  return (
    <div className="painel">
      <aside className="lateral">
        <div className="lateral-marca">
          <img src={`${base}marca-viex.png`} alt="VIEX" />
          <span>Admin</span>
        </div>
        <nav>
          <NavLink to="/" end>Visão geral</NavLink>
          <NavLink to="/corridas">Corridas</NavLink>
          <NavLink to="/motoristas">
            Motoristas
            {pendentes > 0 && <span className="contador" title="Cadastros para aprovar">{pendentes}</span>}
          </NavLink>
          <NavLink to="/passageiros">Passageiros</NavLink>
          <NavLink to="/empresas">Empresas</NavLink>
          <NavLink to="/tarifas">Tarifas</NavLink>
          <NavLink to="/repasses">Repasses e bônus</NavLink>
          <NavLink to="/suporte">Suporte</NavLink>
        </nav>
        <div className="lateral-rodape">
          <span className="ponto-vivo" /> Campo Mourão · PR
          <button className="sair" type="button" onClick={sair}>Sair</button>
        </div>
      </aside>
      <main className="conteudo">
        <Routes>
          <Route path="/" element={<VisaoGeral />} />
          <Route path="/motoristas" element={<Motoristas />} />
          <Route path="/corridas" element={<Corridas />} />
          <Route path="/passageiros" element={<EmBreve titulo="Passageiros" texto="Lista de passageiros, saldo e histórico de corridas." />} />
          <Route path="/empresas" element={<Empresas />} />
          <Route path="/empresas/:id/corridas" element={<EmpresaCorridas />} />
          <Route path="/tarifas" element={<Tarifas />} />
          <Route path="/repasses" element={<EmBreve titulo="Repasses e bônus" texto="Repasses aos motoristas, metas e bônus por categoria." />} />
          <Route path="/suporte" element={<EmBreve titulo="Suporte" texto="Chamados de passageiros e motoristas." />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}
