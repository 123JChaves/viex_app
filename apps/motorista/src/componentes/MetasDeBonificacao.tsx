import { View } from 'react-native';
import { PONTUACAO_MINIMA, textoDaNota, type Metas } from '@viex/dominio';
import { Barra, Cartao, Texto, useTema } from '@viex/ui';

function Linha({ titulo, valor }: { titulo: string; valor: string }) {
  const tema = useTema();
  return (
    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
      <Texto forte>{titulo}</Texto>
      <Texto forte style={{ color: tema.dourado }}>{valor}</Texto>
    </View>
  );
}

export function MetasDeBonificacao({ metas }: { metas: Metas | null }) {
  const tema = useTema();
  return (
    <>
      <Cartao>
        <Linha titulo="Avaliação do motorista" valor={`${metas ? textoDaNota(metas) : '–'} / 5,0`} />
        <Barra valor={metas ? (metas.avaliacao / 5) * 100 : 0} />
      </Cartao>
      <Cartao>
        <Linha titulo="Corridas faturadas" valor={String(metas?.corridasFaturadas ?? '–')} />
        <Texto suave tamanho={12}>Corridas para empresas, pagas em crédito ao motorista.</Texto>
      </Cartao>
      <Cartao>
        <Linha titulo="Pontuação de aceitação" valor={`${metas?.pontuacao ?? '–'} / 100`} />
        <Barra valor={metas?.pontuacao ?? 0} marcador={PONTUACAO_MINIMA} />
        <Texto suave tamanho={12}>
          <Texto forte tamanho={12} style={{ color: tema.sucesso }}>+2</Texto> aceita   <Texto forte tamanho={12} style={{ color: tema.alerta }}>−2</Texto> rejeitada   <Texto forte tamanho={12} style={{ color: tema.alerta }}>−10</Texto> cancelada após aceitar
        </Texto>
        <Texto tamanho={12} style={{ color: tema.alerta }}>Abaixo de {PONTUACAO_MINIMA} pontos o app é bloqueado.</Texto>
      </Cartao>
    </>
  );
}
