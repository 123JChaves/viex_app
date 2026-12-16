import type { ReactNode } from 'react';
import type { Tom } from '@viex/dominio';

export function Cabecalho({ sobretitulo, titulo, atualizadoEm, children }: {
  sobretitulo: string;
  titulo: string;
  atualizadoEm?: Date | null;
  children?: ReactNode;
}) {
  return (
    <header className="cabecalho">
      <div>
        <p className="rotulo">{sobretitulo}</p>
        <h1>{titulo}</h1>
      </div>
      <div className="cabecalho-acoes">
        {atualizadoEm && (
          <span className="atualizado">
            <span className="ponto-vivo" /> Atualizado às {atualizadoEm.toLocaleTimeString('pt-BR')}
          </span>
        )}
        {children}
      </div>
    </header>
  );
}

export function Indicador({ rotulo, valor, destaque }: { rotulo: string; valor: string; destaque?: boolean }) {
  return (
    <div className={destaque ? 'indicador indicador-destaque' : 'indicador'}>
      <p className="rotulo">{rotulo}</p>
      <p className="indicador-valor">{valor}</p>
    </div>
  );
}

export function Selo({ texto, tom = 'neutro' }: { texto: string; tom?: Tom }) {
  return <span className={`selo selo-${tom}`}>{texto}</span>;
}

export function Erro({ mensagem }: { mensagem: string | null }) {
  return mensagem ? <div className="erro" role="alert">{mensagem}</div> : null;
}

/** Barras horizontais em dourado claro, como as colunas do app. */
export function Barras({ itens }: { itens: { rotulo: string; valor: number; texto?: string }[] }) {
  const max = Math.max(1, ...itens.map((i) => i.valor));
  return (
    <div className="barras">
      {itens.map((i) => (
        <div key={i.rotulo} className="barra-linha">
          <span className="barra-rotulo">{i.rotulo}</span>
          <div className="barra-trilho">
            <div className="barra-preenchida" style={{ width: `${(i.valor / max) * 100}%` }} />
          </div>
          <span className="barra-valor">{i.texto ?? i.valor}</span>
        </div>
      ))}
    </div>
  );
}

export function Vazio({ children }: { children: ReactNode }) {
  return <div className="vazio">{children}</div>;
}
