import { Cabecalho } from '../componentes';
import { TabelaTarifas } from './TabelaTarifas';

export function Tarifas() {
  return (
    <>
      <Cabecalho sobretitulo="Campo Mourão · PR" titulo="Tarifas" />
      <TabelaTarifas />
      <p className="nota">Valores provisórios. A edição das tarifas pelo painel entra numa próxima etapa.</p>
    </>
  );
}
