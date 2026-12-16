import { useTarifas } from '@viex/casos-admin';
import { nomeCategoria, reais } from '@viex/dominio';

import { Erro } from '../componentes';

const porcento = (bp: number) => `${(bp / 100).toLocaleString('pt-BR', { maximumFractionDigits: 2 })}%`;

/** Tabela "Tarifas e repasse por categoria", usada na visão geral e na página de tarifas. */
export function TabelaTarifas() {
  const t = useTarifas();
  return (
    <>
      <Erro mensagem={t.erro} />
      <div className="tabela-caixa">
        <table className="tabela-escura">
          <thead>
            <tr>
              <th>Categoria</th>
              <th>Bandeirada</th>
              <th>Por km</th>
              <th>Por minuto</th>
              <th>Tarifa mínima</th>
              <th>Taxa VIEX</th>
            </tr>
          </thead>
          <tbody>
            {(t.dados ?? []).map((x) => (
              <tr key={x.categoria}>
                <td><strong className={x.categoria === 'premium' ? 'texto-dourado' : undefined}>{nomeCategoria(x.categoria)}</strong></td>
                <td>{reais(x.bandeirada)}</td>
                <td>{reais(x.porKm)}</td>
                <td>{reais(x.porMinuto)}</td>
                <td>{reais(x.tarifaMinima)}</td>
                <td>{porcento(x.taxaBP)}</td>
              </tr>
            ))}
            {!t.dados && <tr><td colSpan={6} className="suave">Carregando…</td></tr>}
          </tbody>
        </table>
      </div>
    </>
  );
}
