import { useTarifas } from '@viex/casos-admin';
import { nomeTabelaTarifa, reais, type TabelaTarifa, type Tarifa } from '@viex/dominio';

import { Erro, Selo } from '../componentes';

const porcento = (bp: number) => `${(bp / 100).toLocaleString('pt-BR', { maximumFractionDigits: 2 })}%`;

/** 9000 → "9 km"; 2500 → "2,5 km" */
export const km = (metros: number) => `${(metros / 1000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} km`;

/** Resumo de uma tabela em uma linha, para a visão geral. */
export function comoCobra(tabela: TabelaTarifa) {
  if (tabela.modo === 'faixas') {
    return tabela.faixas
      .map((faixa, indice) => (faixa.ateMetros ? `até ${km(faixa.ateMetros)}: ${reais(faixa.preco)}` : `acima de ${km(tabela.faixas[indice - 1]?.ateMetros ?? 0)}: ${reais(faixa.preco)}`))
      .join(' · ');
  }
  return `${reais(tabela.bandeirada)} + ${reais(tabela.porKm)}/km + ${reais(tabela.porMinuto)}/min`;
}

function minima(tabela: TabelaTarifa) {
  if (tabela.modo === 'faixas') return '—';
  return tabela.minimaAteMetros ? `${reais(tabela.tarifaMinima)} até ${km(tabela.minimaAteMetros)}` : reais(tabela.tarifaMinima);
}

/** Tabela "Tarifas e repasse" da visão geral. */
export function TabelaTarifas() {
  const tarifas = useTarifas();
  return <QuadroTarifas tarifas={tarifas.dados} erro={tarifas.erro} />;
}

/** A tabela em si; a página de tarifas passa a própria lista, que recarrega ao salvar. */
export function QuadroTarifas({ tarifas, erro }: { tarifas: Tarifa[] | null; erro: string | null }) {
  return (
    <>
      <Erro mensagem={erro} />
      <div className="tabela-caixa">
        <table className="tabela-escura">
          <thead>
            <tr>
              <th>Tabela</th>
              <th>Como cobra</th>
              <th>Tarifa mínima</th>
              <th>Taxa VIEX</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {(tarifas ?? []).map((tarifa) => (
              <tr key={tarifa.chave}>
                <td><strong className={tarifa.chave === 'premium' ? 'texto-dourado' : undefined}>{nomeTabelaTarifa(tarifa.chave)}</strong></td>
                <td>{tarifa.modo === 'faixas' ? 'Por faixa de km: ' : ''}{comoCobra(tarifa)}</td>
                <td>{minima(tarifa)}</td>
                <td>{porcento(tarifa.taxaBP)}</td>
                <td>{tarifa.provisoria && <Selo texto="Provisória" />}</td>
              </tr>
            ))}
            {!tarifas && <tr><td colSpan={5} className="suave">Carregando…</td></tr>}
          </tbody>
        </table>
      </div>
    </>
  );
}
