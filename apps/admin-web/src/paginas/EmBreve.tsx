import { Cabecalho } from '../componentes';

/** Páginas do menu que ainda não foram construídas. */
export function EmBreve({ titulo, texto }: { titulo: string; texto: string }) {
  return (
    <>
      <Cabecalho sobretitulo="Campo Mourão · PR" titulo={titulo} />
      <div className="bloco em-breve">
        <span className="selo selo-dourado">Em breve</span>
        <p>{texto}</p>
      </div>
    </>
  );
}
