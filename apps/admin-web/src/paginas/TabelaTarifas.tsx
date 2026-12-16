import { useTarifas } from '@viex/casos-admin';
import { nomeCategoria, reais } from '@viex/dominio';

import { Erro } from '../componentes';

const porcento = (bp: number) => `${(bp / 100).toLocaleString('pt-BR', { maximumFractionDigits: 2 })}%`;

/** Tabela "Tarifas e repasse por categoria", usada na visão geral e na página de tarifas. */
export function TabelaTarifas() {
  const tarifas = useTarifas();
  return (
    <>
      <Erro mensagem={tarifas.erro} />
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
            {(tarifas.dados ?? []).map((tarifa) => (
              <tr key={tarifa.categoria}>
                <td><strong className={tarifa.categoria === 'premium' ? 'texto-dourado' : undefined}>{nomeCategoria(tarifa.categoria)}</strong></td>
                <td>{reais(tarifa.bandeirada)}</td>
                <td>{reais(tarifa.porKm)}</td>
                <td>{reais(tarifa.porMinuto)}</td>
                <td>{reais(tarifa.tarifaMinima)}</td>
                <td>{porcento(tarifa.taxaBP)}</td>
              </tr>
            ))}
            {!tarifas.dados && <tr><td colSpan={6} className="suave">Carregando…</td></tr>}
          </tbody>
        </table>
      </div>
    </>
  );
}
