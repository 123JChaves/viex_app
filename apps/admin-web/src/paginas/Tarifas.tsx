import { useEffect, useState, type FormEvent } from 'react';
import { useTarifas } from '@viex/casos-admin';
import {
  CHAVES_TARIFA, centavosDeTexto, estimarTarifa, limparValorDigitado, nomeTabelaTarifa, reais, textoDeCentavos,
  type ChaveTarifa, type ModoTarifa, type TabelaTarifa, type Tarifa,
} from '@viex/dominio';

import { Cabecalho, Erro } from '../componentes';
import { QuadroTarifas, km } from './TabelaTarifas';

/** Valores como a pessoa digita (vírgula decimal), antes de virar centavos e metros. */
type Rascunho = {
  modo: ModoTarifa;
  bandeirada: string;
  porKm: string;
  porMinuto: string;
  tarifaMinima: string;
  minimaAteKm: string;
  faixas: { ateKm: string; preco: string }[];
};

const textoDeKm = (metros: number) => (metros ? (metros / 1000).toLocaleString('pt-BR', { maximumFractionDigits: 1 }) : '');
const metrosDeTexto = (texto: string) => Math.round((Number(texto.replace(/\./g, '').replace(',', '.')) || 0) * 1000);

const FAIXAS_SUGERIDAS = [{ ateKm: '9', preco: '' }, { ateKm: '15', preco: '' }, { ateKm: '', preco: '' }];

function paraRascunho(tarifa: Tarifa): Rascunho {
  return {
    modo: tarifa.modo,
    bandeirada: textoDeCentavos(tarifa.bandeirada),
    porKm: textoDeCentavos(tarifa.porKm),
    porMinuto: textoDeCentavos(tarifa.porMinuto),
    tarifaMinima: textoDeCentavos(tarifa.tarifaMinima),
    minimaAteKm: textoDeKm(tarifa.minimaAteMetros),
    faixas: tarifa.faixas.length
      ? tarifa.faixas.map((faixa) => ({ ateKm: textoDeKm(faixa.ateMetros), preco: textoDeCentavos(faixa.preco) }))
      : FAIXAS_SUGERIDAS,
  };
}

function paraTabela(rascunho: Rascunho): TabelaTarifa {
  return {
    modo: rascunho.modo,
    bandeirada: centavosDeTexto(rascunho.bandeirada),
    porKm: centavosDeTexto(rascunho.porKm),
    porMinuto: centavosDeTexto(rascunho.porMinuto),
    tarifaMinima: centavosDeTexto(rascunho.tarifaMinima),
    minimaAteMetros: metrosDeTexto(rascunho.minimaAteKm),
    faixas: rascunho.faixas.map((faixa, indice) => ({
      ateMetros: indice === rascunho.faixas.length - 1 ? 0 : metrosDeTexto(faixa.ateKm),
      preco: centavosDeTexto(faixa.preco),
    })),
  };
}

const EXEMPLOS = [
  { metros: 3000, segundos: 8 * 60 },
  { metros: 8000, segundos: 16 * 60 },
  { metros: 12000, segundos: 22 * 60 },
  { metros: 20000, segundos: 30 * 60 },
];

export function Tarifas() {
  const tarifas = useTarifas();
  const [chave, setChave] = useState<ChaveTarifa>('comum');
  const [rascunho, setRascunho] = useState<Rascunho | null>(null);
  const [aviso, setAviso] = useState<string | null>(null);
  const carregou = tarifas.dados !== null;

  // Troca de tabela (ou primeira carga): o formulário mostra os valores gravados.
  // Depois de salvar, o rascunho fica como está (já é o que foi gravado).
  useEffect(() => {
    const emUso = tarifas.dados?.find((tarifa) => tarifa.chave === chave);
    if (emUso) setRascunho(paraRascunho(emUso));
    setAviso(null);
  }, [chave, carregou]);

  const mudar = (campo: keyof Omit<Rascunho, 'modo' | 'faixas'>, valor: string) =>
    setRascunho((atual) => atual && { ...atual, [campo]: limparValorDigitado(valor) });
  const mudarFaixa = (indice: number, campo: 'ateKm' | 'preco', valor: string) =>
    setRascunho((atual) => atual && { ...atual, faixas: atual.faixas.map((faixa, posicao) => (posicao === indice ? { ...faixa, [campo]: limparValorDigitado(valor) } : faixa)) });
  const adicionarFaixa = () =>
    setRascunho((atual) => atual && { ...atual, faixas: [...atual.faixas.slice(0, -1), { ateKm: '', preco: '' }, atual.faixas[atual.faixas.length - 1]] });
  const removerFaixa = (indice: number) =>
    setRascunho((atual) => atual && { ...atual, faixas: atual.faixas.filter((_, posicao) => posicao !== indice) });

  const salvar = async (evento: FormEvent) => {
    evento.preventDefault();
    if (!rascunho) return;
    setAviso(null);
    if (await tarifas.salvar(chave, paraTabela(rascunho))) setAviso(`Tarifa ${nomeTabelaTarifa(chave)} gravada. Vale para as próximas corridas.`);
  };

  const tabela = rascunho && paraTabela(rascunho);

  return (
    <>
      <Cabecalho sobretitulo="Campo Mourão · PR" titulo="Tarifas" />
      <QuadroTarifas tarifas={tarifas.dados} erro={tarifas.erro} />

      <form className="bloco formulario secao" onSubmit={salvar}>
        <strong>Editar tarifa</strong>
        <div className="abas" role="tablist">
          {CHAVES_TARIFA.map((opcao) => (
            <button key={opcao} type="button" role="tab" aria-selected={chave === opcao} className={chave === opcao ? 'aba ativa' : 'aba'}
              onClick={() => setChave(opcao)}>{nomeTabelaTarifa(opcao)}</button>
          ))}
        </div>
        {chave === 'empresas' && <p className="nota">Vale nas corridas faturadas, pagas pela empresa.</p>}

        {rascunho && tabela && (
          <>
            <div className="abas" role="tablist" aria-label="Forma de cobrar">
              <button type="button" role="tab" aria-selected={rascunho.modo === 'km_minuto'} className={rascunho.modo === 'km_minuto' ? 'aba ativa' : 'aba'}
                onClick={() => setRascunho({ ...rascunho, modo: 'km_minuto' })}>Por km e minuto</button>
              <button type="button" role="tab" aria-selected={rascunho.modo === 'faixas'} className={rascunho.modo === 'faixas' ? 'aba ativa' : 'aba'}
                onClick={() => setRascunho({ ...rascunho, modo: 'faixas' })}>Preço fixo por faixa de km</button>
            </div>

            {rascunho.modo === 'km_minuto' ? (
              <div className="campos">
                <label>Preço base (R$)<input value={rascunho.bandeirada} onChange={(evento) => mudar('bandeirada', evento.target.value)} inputMode="decimal" /></label>
                <label>Por km (R$)<input value={rascunho.porKm} onChange={(evento) => mudar('porKm', evento.target.value)} inputMode="decimal" /></label>
                <label>Por minuto (R$)<input value={rascunho.porMinuto} onChange={(evento) => mudar('porMinuto', evento.target.value)} inputMode="decimal" /></label>
                <label>Tarifa mínima (R$)<input value={rascunho.tarifaMinima} onChange={(evento) => mudar('tarifaMinima', evento.target.value)} inputMode="decimal" /></label>
                <label>Mínima até (km)<input value={rascunho.minimaAteKm} onChange={(evento) => mudar('minimaAteKm', evento.target.value)} inputMode="decimal" placeholder="vazio = sempre calcula" /></label>
              </div>
            ) : (
              <div className="faixas">
                {rascunho.faixas.map((faixa, indice) => {
                  const ultima = indice === rascunho.faixas.length - 1;
                  const anterior = rascunho.faixas[indice - 1]?.ateKm;
                  return (
                    <div className="faixa" key={indice}>
                      {ultima ? (
                        <span className="faixa-rotulo">Acima de {anterior || '…'} km</span>
                      ) : (
                        <label>Até (km)<input value={faixa.ateKm} onChange={(evento) => mudarFaixa(indice, 'ateKm', evento.target.value)} inputMode="decimal" /></label>
                      )}
                      <label>Preço (R$)<input value={faixa.preco} onChange={(evento) => mudarFaixa(indice, 'preco', evento.target.value)} inputMode="decimal" /></label>
                      {!ultima && rascunho.faixas.length > 2 && (
                        <button type="button" className="botao botao-pequeno botao-perigo" onClick={() => removerFaixa(indice)}>Tirar</button>
                      )}
                    </div>
                  );
                })}
                {rascunho.faixas.length < 10 && (
                  <div><button type="button" className="botao botao-pequeno botao-secundario" onClick={adicionarFaixa}>Mais uma faixa</button></div>
                )}
                <p className="nota">Preço fixo pela distância. Os minutos não contam.</p>
              </div>
            )}

            <div className="previa">
              <span className="suave">Prévia:</span>
              {EXEMPLOS.map((exemplo) => (
                <span key={exemplo.metros}>{km(exemplo.metros)}{rascunho.modo === 'km_minuto' ? `, ${exemplo.segundos / 60} min` : ''}: <strong>{reais(estimarTarifa(tabela, exemplo.metros, exemplo.segundos))}</strong></span>
              ))}
            </div>
          </>
        )}

        <Erro mensagem={tarifas.erroAoSalvar} />
        {aviso && <p className="sucesso">{aviso}</p>}
        <div><button className="botao botao-pequeno" type="submit" disabled={!rascunho || tarifas.salvando}>Salvar tarifa {nomeTabelaTarifa(chave)}</button></div>
      </form>
    </>
  );
}
