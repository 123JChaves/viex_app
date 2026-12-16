// Dados ilustrativos do extrato: o backend ainda não agrega ganhos por período.
export type Periodo = 'dia' | 'semana' | 'mes' | 'ano';

export const PERIODOS: { periodo: Periodo; nome: string }[] = [
  { periodo: 'dia', nome: 'Dia' },
  { periodo: 'semana', nome: 'Semana' },
  { periodo: 'mes', nome: 'Mês' },
  { periodo: 'ano', nome: 'Ano' },
];

const DIAS_DO_MES = 30;
const diasMarcados = [1, 5, 10, 15, 20, 25, 30];

export const extratoIlustrativo: Record<Periodo, { titulo: string; rotulos: string[]; valores: number[]; legenda: string }> = {
  dia: { titulo: 'Ganho do dia', legenda: 'Cada coluna é um bloco de 2 horas', rotulos: ['6h', '8h', '10h', '12h', '14h', '16h', '18h', '20h', '22h'], valores: [40, 95, 60, 70, 55, 110, 140, 90, 30] },
  semana: { titulo: 'Ganho da semana', legenda: 'Cada coluna é um dia da semana', rotulos: ['Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb', 'Dom'], valores: [210, 230, 120, 130, 220, 205, 180] },
  mes: {
    titulo: 'Ganho do mês',
    legenda: 'Cada coluna é um dia do mês',
    rotulos: Array.from({ length: DIAS_DO_MES }, (_, indice) => (diasMarcados.includes(indice + 1) ? String(indice + 1) : '')),
    valores: Array.from({ length: DIAS_DO_MES }, (_, indice) => 120 + ((indice * 53) % 130)),
  },
  ano: { titulo: 'Ganho do ano', legenda: 'Cada coluna é um mês', rotulos: ['J', 'F', 'M', 'A', 'M', 'J', 'J', 'A', 'S', 'O', 'N', 'D'], valores: [3.1, 3.4, 3.9, 3.6, 4.2, 4.0, 4.4, 4.1, 4.6, 4.8, 4.5, 5.0] },
};
