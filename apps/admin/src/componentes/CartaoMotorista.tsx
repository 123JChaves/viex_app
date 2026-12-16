import { View } from 'react-native';
import { nomeCategoria, reais, situacaoDoMotorista, textoDaNota, type MotoristaComMetas } from '@viex/dominio';
import { Botao, Cartao, Selo, Texto, Titulo } from '@viex/ui';

type Props = {
  motorista: MotoristaComMetas;
  ocupado: boolean;
  aoAprovar: () => void;
  aoSuspender: () => void;
};

export function CartaoMotorista({ motorista, ocupado, aoAprovar, aoSuspender }: Props) {
  const situacao = situacaoDoMotorista(motorista);
  return (
    <Cartao style={{ gap: 10 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start', gap: 10 }}>
        <View style={{ flex: 1, gap: 2 }}>
          <Titulo tamanho={16}>{motorista.nome}</Titulo>
          <Texto suave tamanho={12}>{nomeCategoria(motorista.categoria)} · cadastro em {new Date(motorista.criadoEm).toLocaleDateString('pt-BR')}</Texto>
        </View>
        <Selo texto={situacao.texto} tom={situacao.tom} />
      </View>
      {motorista.aprovado ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 16 }}>
          <Texto suave tamanho={12}>Pontuação <Texto forte tamanho={12}>{motorista.metas.pontuacao}/100</Texto></Texto>
          <Texto suave tamanho={12}>Avaliação <Texto forte tamanho={12}>{textoDaNota(motorista.metas)}</Texto></Texto>
          <Texto suave tamanho={12}>Créditos <Texto forte tamanho={12}>{reais(motorista.metas.saldoCreditos)}</Texto></Texto>
        </View>
      ) : (
        <Texto suave tamanho={12}>Documentos: [conferência de CNH, CRLV e fotos do veículo entra na próxima etapa]</Texto>
      )}
      {motorista.aprovado
        ? <Botao titulo="Suspender" variante="perigo" carregando={ocupado} onPress={aoSuspender} />
        : <Botao titulo="Aprovar" carregando={ocupado} onPress={aoAprovar} />}
    </Cartao>
  );
}
