import { Pressable, ScrollView, View } from 'react-native';
import { CATEGORIAS_CNH, nomeCategoria, textoPendencias } from '@viex/dominio';
import { Botao, Cabecalho, Campo, Cartao, CartaoEsqueleto, Erro, Linha, Opcoes, Rotulo, Selo, Tela, Texto, useTema } from '@viex/ui';

import { useCadastro } from '../casos/useCadastro';

export default function Cadastro() {
  const tema = useTema();
  const cadastro = useCadastro();
  const { formulario, mudar, motorista } = cadastro;

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Meu cadastro" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 24 }} keyboardShouldPersistTaps="handled">
        {cadastro.carregando || !motorista ? <CartaoEsqueleto linhas={3} /> : (
          <>
            <Cartao style={{ gap: 6 }}>
              {motorista.pendencias.length > 0
                ? <Texto>{textoPendencias(motorista.pendencias)}.</Texto>
                : <Texto>{motorista.aprovado ? 'Cadastro aprovado.' : 'Tudo enviado. A VIEX está conferindo.'}</Texto>}
              {motorista.aprovado && <Texto suave tamanho={12}>Se mudar algum dado ou foto, a VIEX confere de novo antes de você voltar a ficar online.</Texto>}
            </Cartao>

            <Cartao style={{ gap: 10 }}>
              <Rotulo cor={tema.textoSuave}>Seus dados</Rotulo>
              <Linha rotulo="Nome" valor={motorista.nome} />
              <Linha rotulo="Categoria" valor={nomeCategoria(motorista.categoria)} cor={tema.dourado} />
              <Campo rotulo="CPF" placeholder="CPF" teclado="number-pad" valor={formulario.cpf} onChange={(texto) => mudar('cpf', texto)} />
            </Cartao>

            <Cartao style={{ gap: 10 }}>
              <Rotulo cor={tema.textoSuave}>Carro</Rotulo>
              <Campo rotulo="Placa" placeholder="Placa (ABC1D23)" valor={formulario.placa} onChange={(texto) => mudar('placa', texto.toUpperCase())} />
              <Campo rotulo="Marca" placeholder="Marca" maiusculas="words" valor={formulario.marca} onChange={(texto) => mudar('marca', texto)} />
              <Campo rotulo="Modelo" placeholder="Modelo" maiusculas="words" valor={formulario.modelo} onChange={(texto) => mudar('modelo', texto)} />
              <View style={{ flexDirection: 'row', gap: 10 }}>
                <View style={{ flex: 1 }}><Campo rotulo="Cor" placeholder="Cor" maiusculas="words" valor={formulario.cor} onChange={(texto) => mudar('cor', texto)} /></View>
                <View style={{ flex: 1 }}><Campo rotulo="Ano" placeholder="Ano" teclado="number-pad" valor={formulario.ano} onChange={(texto) => mudar('ano', texto.replace(/\D/g, '').slice(0, 4))} /></View>
              </View>
              {motorista.categoria === 'premium' && <Texto suave tamanho={12}>Premium: carro com até 5 anos de uso.</Texto>}
            </Cartao>

            <Cartao style={{ gap: 10 }}>
              <Rotulo cor={tema.textoSuave}>CNH</Rotulo>
              <Campo rotulo="Número da CNH" placeholder="Número da CNH (11 números)" teclado="number-pad" valor={formulario.cnhNumero} onChange={(texto) => mudar('cnhNumero', texto)} />
              <Campo rotulo="Validade da CNH" placeholder="Validade (dia/mês/ano)" teclado="number-pad" valor={formulario.cnhValidade} onChange={(texto) => mudar('cnhValidade', comBarras(texto))} />
              <Texto suave tamanho={12}>Categoria</Texto>
              <Opcoes opcoes={CATEGORIAS_CNH.map((categoria) => ({ valor: categoria, rotulo: categoria }))} valor={formulario.cnhCategoria} onChange={(categoria) => mudar('cnhCategoria', categoria)} />
              <Pressable accessibilityRole="checkbox" accessibilityState={{ checked: formulario.cnhEar }} onPress={() => mudar('cnhEar', !formulario.cnhEar)}
                style={{ flexDirection: 'row', alignItems: 'center', gap: 10, paddingVertical: 4 }}>
                <View style={{ width: 22, height: 22, borderRadius: 6, borderWidth: 1.5, borderColor: formulario.cnhEar ? tema.dourado : tema.borda, backgroundColor: formulario.cnhEar ? tema.dourado : 'transparent', alignItems: 'center', justifyContent: 'center' }}>
                  {formulario.cnhEar && <Texto forte tamanho={13} style={{ color: tema.botaoTexto }}>✓</Texto>}
                </View>
                <Texto style={{ flex: 1 }}>Minha CNH tem a observação EAR (exerce atividade remunerada)</Texto>
              </Pressable>
            </Cartao>

            <Botao titulo="Salvar dados" carregando={cadastro.salvando} onPress={cadastro.salvar} />

            <CartaoFoto titulo="Foto da CNH" dica="Aberta, com a foto e os dados legíveis." enviada={motorista.cadastro.temFotoCnh}
              enviando={cadastro.enviando === 'cnh'} aoEnviar={(origem) => cadastro.enviarFoto('cnh', origem)} />
            <CartaoFoto titulo="Foto do CRLV" dica="Documento do carro, com a placa legível." enviada={motorista.cadastro.temFotoCrlv}
              enviando={cadastro.enviando === 'crlv'} aoEnviar={(origem) => cadastro.enviarFoto('crlv', origem)} />
          </>
        )}
        {cadastro.aviso && <Texto style={{ textAlign: 'center', color: cadastro.aviso === 'Dados salvos.' ? tema.sucesso : tema.alerta }}>{cadastro.aviso}</Texto>}
        <Erro mensagem={cadastro.erro} />
      </ScrollView>
    </Tela>
  );
}

/** Põe as barras da data enquanto digita: 31122027 vira 31/12/2027. */
function comBarras(texto: string) {
  const numeros = texto.replace(/\D/g, '').slice(0, 8);
  return [numeros.slice(0, 2), numeros.slice(2, 4), numeros.slice(4)].filter(Boolean).join('/');
}

function CartaoFoto({ titulo, dica, enviada, enviando, aoEnviar }: {
  titulo: string;
  dica: string;
  enviada: boolean;
  enviando: boolean;
  aoEnviar: (origem: 'camera' | 'galeria') => void;
}) {
  return (
    <Cartao style={{ gap: 10 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <Texto forte>{titulo}</Texto>
        <Selo texto={enviada ? 'Enviada' : 'Falta enviar'} tom={enviada ? 'sucesso' : 'dourado'} />
      </View>
      <Texto suave tamanho={12}>{dica}</Texto>
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <View style={{ flex: 1 }}><Botao titulo={enviada ? 'Tirar outra' : 'Tirar foto'} carregando={enviando} onPress={() => aoEnviar('camera')} /></View>
        <View style={{ flex: 1 }}><Botao titulo="Da galeria" variante="contorno" desabilitado={enviando} onPress={() => aoEnviar('galeria')} /></View>
      </View>
    </Cartao>
  );
}
