import { View } from 'react-native';
import { dataBr, nomeCategoria, podeAprovar, reais, situacaoDoMotorista, textoDaNota, textoPendencias, type MotoristaComMetas } from '@viex/dominio';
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
      ) : motorista.pendencias.length > 0 ? (
        <Texto suave tamanho={12}>{textoPendencias(motorista.pendencias)}</Texto>
      ) : (
        <View style={{ gap: 2 }}>
          <Texto suave tamanho={12}>
            {motorista.cadastro.marca} {motorista.cadastro.modelo} {motorista.cadastro.cor} {motorista.cadastro.ano} · placa {motorista.cadastro.placa}
          </Texto>
          <Texto suave tamanho={12}>CNH {motorista.cadastro.cnhCategoria}, válida até {dataBr(motorista.cadastro.cnhValidade)}. Confira as fotos no painel web.</Texto>
        </View>
      )}
      {motorista.aprovado
        ? <Botao titulo="Suspender" variante="perigo" carregando={ocupado} onPress={aoSuspender} />
        : <Botao titulo="Aprovar" carregando={ocupado} desabilitado={!podeAprovar(motorista)} onPress={aoAprovar} />}
    </Cartao>
  );
}
