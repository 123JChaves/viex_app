import { FlatList } from 'react-native';
import { useMotoristasAdmin, type FiltroMotoristas } from '@viex/casos-admin';
import { Cabecalho, Erro, Opcoes, Tela, Texto } from '@viex/ui';

import { CartaoMotorista } from '../componentes/CartaoMotorista';

// No celular, só os dois filtros mais usados.
const FILTROS: { valor: FiltroMotoristas; nome: string }[] = [
  { valor: 'pendentes', nome: 'Para aprovar' },
  { valor: 'todos', nome: 'Todos' },
];

export default function Motoristas() {
  const m = useMotoristasAdmin('pendentes');
  const vazio = m.filtro === 'pendentes' ? 'Nenhum cadastro aguardando aprovação.' : 'Nenhum motorista cadastrado.';

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Motoristas" />
      <Opcoes
        opcoes={FILTROS.map((f) => ({ valor: f.valor, rotulo: `${f.nome} (${m.quantos(f.valor)})` }))}
        valor={m.filtro}
        onChange={m.setFiltro}
      />
      <Erro mensagem={m.erro} />
      <FlatList
        data={m.lista}
        keyExtractor={(x) => x.id}
        contentContainerStyle={{ gap: 10, paddingBottom: 24 }}
        ListEmptyComponent={m.carregado ? <Texto suave>{vazio}</Texto> : undefined}
        renderItem={({ item }) => (
          <CartaoMotorista
            motorista={item}
            ocupado={m.emAcao === item.id}
            aoAprovar={() => m.aprovar(item.id)}
            aoSuspender={() => m.suspender(item.id)}
          />
        )}
      />
    </Tela>
  );
}
