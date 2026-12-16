import { useState } from 'react';
import { KeyboardAvoidingView, Platform, ScrollView, View } from 'react-native';
import { acesso, type Acesso } from '@viex/api';
import { CATEGORIAS, cpfValido, formatarCpf, nomeCategoria, type Categoria } from '@viex/dominio';

import { Botao, Campo, Cartao, Erro, Marca, Opcoes, Rotulo, Texto, Titulo } from './componentes';
import { useSessaoOpcional } from './sessao';
import { useTema } from './tema';

const NOME_DO_APP = { passageiro: 'Passageiro', motorista: 'Motorista', admin: 'Administração' } as const;

/** Entrar ou criar conta com telefone e senha. O admin só entra (a conta vem do .env). */
export function TelaAcesso() {
  const tema = useTema();
  const sessao = useSessaoOpcional();
  const papel = sessao?.papel ?? 'passageiro';
  const podeCadastrar = papel !== 'admin';
  const [modo, setModo] = useState<'entrar' | 'cadastrar'>('entrar');
  const [nome, setNome] = useState('');
  const [telefone, setTelefone] = useState('');
  const [cpf, setCpf] = useState('');
  const [senha, setSenha] = useState('');
  const [categoria, setCategoria] = useState<Categoria>('comum');
  const [ocupado, setOcupado] = useState(false);
  const [erro, setErro] = useState<string | null>(null);
  const cadastro = modo === 'cadastrar';
  const pedeCpf = cadastro && papel === 'passageiro';

  async function enviar() {
    setErro(null);
    if (cadastro && !nome.trim()) return setErro('Informe seu nome.');
    if (telefone.replace(/\D/g, '').length < 10) return setErro('Informe o telefone com DDD.');
    if (pedeCpf && !cpfValido(cpf)) return setErro('CPF inválido: confira os 11 números.');
    if (senha.length < 6) return setErro('A senha precisa ter pelo menos 6 caracteres.');
    setOcupado(true);
    try {
      let login: Acesso | null;
      if (!cadastro) login = await acesso.entrar(papel, telefone, senha);
      else if (papel === 'motorista') login = await acesso.cadastrarMotorista({ nome, telefone, senha, categoria });
      else login = await acesso.cadastrarPassageiro({ nome, telefone, cpf, senha });
      if (login) await sessao?.entrou(login);
    } catch (erro) {
      setErro((erro as Error).message || 'Não foi possível falar com o servidor.');
    } finally {
      setOcupado(false);
    }
  }

  return (
    <KeyboardAvoidingView style={{ flex: 1, backgroundColor: tema.fundo }} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView contentContainerStyle={{ flexGrow: 1, justifyContent: 'center', padding: 24, gap: 16 }} keyboardShouldPersistTaps="handled">
        <View style={{ alignItems: 'center', gap: 8, marginBottom: 8 }}>
          <Marca altura={44} />
          <Rotulo cor={tema.textoSuave}>{NOME_DO_APP[papel]}</Rotulo>
        </View>
        <Titulo>{cadastro ? 'Criar conta' : 'Entrar'}</Titulo>
        {podeCadastrar && (
          <Opcoes
            opcoes={[{ valor: 'entrar', rotulo: 'Já tenho conta' }, { valor: 'cadastrar', rotulo: 'Criar conta' }]}
            valor={modo}
            onChange={(modo) => {
              setModo(modo);
              setErro(null);
            }}
          />
        )}
        <Cartao style={{ gap: 12 }}>
          {cadastro && <Campo rotulo="Nome" placeholder="Seu nome" valor={nome} onChange={setNome} maiusculas="words" />}
          <Campo rotulo="Telefone" placeholder="Telefone com DDD" teclado="phone-pad" valor={telefone} onChange={setTelefone} />
          {pedeCpf && (
            <Campo rotulo="CPF" placeholder="000.000.000-00" teclado="number-pad" valor={cpf} onChange={(texto) => setCpf(formatarCpf(texto))} />
          )}
          <Campo rotulo="Senha" placeholder={cadastro ? 'Crie uma senha (mínimo 6)' : 'Senha'} seguro valor={senha} onChange={setSenha} />
          {cadastro && papel === 'motorista' && (
            <View style={{ gap: 8 }}>
              <Texto forte>Categoria do seu carro</Texto>
              <Opcoes opcoes={CATEGORIAS.map((categoria) => ({ valor: categoria, rotulo: nomeCategoria(categoria) }))} valor={categoria} onChange={setCategoria} />
              <Texto suave tamanho={13}>A VIEX confere seus documentos e aprova o cadastro antes de você poder ficar online.</Texto>
            </View>
          )}
        </Cartao>
        <Erro mensagem={erro} />
        <Botao titulo={cadastro ? 'Criar conta' : 'Entrar'} onPress={enviar} carregando={ocupado} />
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
