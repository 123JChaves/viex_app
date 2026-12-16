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
  const motoristas = useMotoristasAdmin('pendentes');
  const vazio = motoristas.filtro === 'pendentes' ? 'Nenhum cadastro aguardando aprovação.' : 'Nenhum motorista cadastrado.';

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Motoristas" />
      <Opcoes
        opcoes={FILTROS.map((opcao) => ({ valor: opcao.valor, rotulo: `${opcao.nome} (${motoristas.quantos(opcao.valor)})` }))}
        valor={motoristas.filtro}
        onChange={motoristas.setFiltro}
      />
      <Erro mensagem={motoristas.erro} />
      <FlatList
        data={motoristas.lista}
        keyExtractor={(motorista) => motorista.id}
        contentContainerStyle={{ gap: 10, paddingBottom: 24 }}
        ListEmptyComponent={motoristas.carregado ? <Texto suave>{vazio}</Texto> : undefined}
        renderItem={({ item }) => (
          <CartaoMotorista
            motorista={item}
            ocupado={motoristas.emAcao === item.id}
            aoAprovar={() => motoristas.aprovar(item.id)}
            aoSuspender={() => motoristas.suspender(item.id)}
          />
        )}
      />
    </Tela>
  );
}
