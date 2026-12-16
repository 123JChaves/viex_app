import { useCallback, useEffect, useState } from 'react';
import * as ImagePicker from 'expo-image-picker';
import { motoristas, useAcao, useConsulta } from '@viex/api';
import { CATEGORIAS_CNH, dataBr, dataIso, placaValida, type FotoDocumento, type Motorista } from '@viex/dominio';

import { useMotorista } from './sessao';

export type Formulario = {
  cpf: string;
  placa: string;
  marca: string;
  modelo: string;
  cor: string;
  ano: string;
  cnhNumero: string;
  cnhCategoria: string;
  cnhValidade: string;
  cnhEar: boolean;
};

const VAZIO: Formulario = { cpf: '', placa: '', marca: '', modelo: '', cor: '', ano: '', cnhNumero: '', cnhCategoria: 'B', cnhValidade: '', cnhEar: false };

function doMotorista(motorista: Motorista): Formulario {
  const cadastro = motorista.cadastro;
  return {
    cpf: cadastro.cpf, placa: cadastro.placa, marca: cadastro.marca, modelo: cadastro.modelo, cor: cadastro.cor,
    ano: cadastro.ano ? String(cadastro.ano) : '', cnhNumero: cadastro.cnhNumero, cnhCategoria: cadastro.cnhCategoria || 'B',
    cnhValidade: dataBr(cadastro.cnhValidade), cnhEar: cadastro.cnhEar,
  };
}

/** Confere no celular o que dá para conferir antes de mandar (o servidor confere tudo de novo). */
function conferir(formulario: Formulario): string | null {
  if (formulario.cpf.replace(/\D/g, '').length !== 11) return 'Confira o CPF (11 números).';
  if (!placaValida(formulario.placa)) return 'Confira a placa (ABC1D23 ou ABC-1234).';
  if (!formulario.marca.trim() || !formulario.modelo.trim() || !formulario.cor.trim()) return 'Preencha marca, modelo e cor do carro.';
  if (!/^\d{4}$/.test(formulario.ano)) return 'Informe o ano do carro (4 números).';
  if (formulario.cnhNumero.replace(/\D/g, '').length !== 11) return 'Confira o número da CNH (11 números).';
  if (!CATEGORIAS_CNH.includes(formulario.cnhCategoria)) return 'Escolha a categoria da CNH.';
  if (!dataIso(formulario.cnhValidade)) return 'Informe a validade da CNH (dia/mês/ano).';
  if (!formulario.cnhEar) return 'A CNH precisa ter a observação EAR (exerce atividade remunerada).';
  return null;
}

/** Caso de uso "completar o cadastro": dados do carro e da CNH, e fotos da CNH e do CRLV. */
export function useCadastro() {
  const { id } = useMotorista();
  const buscar = useCallback(() => motoristas.consultar(id), [id]);
  const consulta = useConsulta(id ? buscar : null);
  const [motorista, setMotorista] = useState<Motorista | null>(null);
  const [formulario, setFormulario] = useState<Formulario>(VAZIO);
  const [aviso, setAviso] = useState<string | null>(null);
  const [enviando, setEnviando] = useState<FotoDocumento | null>(null);
  const acao = useAcao();

  useEffect(() => {
    if (consulta.dados) {
      setMotorista(consulta.dados);
      setFormulario(doMotorista(consulta.dados));
    }
  }, [consulta.dados]);

  const mudar = <K extends keyof Formulario>(campo: K, valor: Formulario[K]) => {
    setAviso(null);
    setFormulario((atual) => ({ ...atual, [campo]: valor }));
  };

  const salvar = async () => {
    const problema = conferir(formulario);
    if (problema) return setAviso(problema);
    const salvo = await acao.executar(() => motoristas.atualizarCadastro(id, {
      ...formulario, ano: Number(formulario.ano), cnhValidade: dataIso(formulario.cnhValidade) ?? '',
    }));
    if (salvo) {
      setMotorista(salvo);
      setAviso('Dados salvos.');
    }
  };

  /** Tira a foto (ou escolhe da galeria) e manda para a VIEX. */
  const enviarFoto = async (foto: FotoDocumento, origem: 'camera' | 'galeria') => {
    setAviso(null);
    const permissao = origem === 'camera' ? await ImagePicker.requestCameraPermissionsAsync() : await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permissao.granted) return setAviso(origem === 'camera' ? 'Permita o uso da câmera nos ajustes do celular.' : 'Permita o acesso às fotos nos ajustes do celular.');
    const opcoes: ImagePicker.ImagePickerOptions = { mediaTypes: ['images'], quality: 0.6 };
    const escolha = origem === 'camera' ? await ImagePicker.launchCameraAsync(opcoes) : await ImagePicker.launchImageLibraryAsync(opcoes);
    if (escolha.canceled || !escolha.assets[0]) return;
    setEnviando(foto);
    const salvo = await acao.executar(async () => {
      const imagem = await (await fetch(escolha.assets[0].uri)).blob();
      return motoristas.enviarFoto(id, foto, imagem);
    });
    setEnviando(null);
    if (salvo) setMotorista(salvo);
  };

  return {
    carregando: motorista === null,
    motorista,
    formulario, mudar, salvar,
    salvando: acao.ocupado && enviando === null,
    enviarFoto, enviando,
    aviso,
    erro: acao.erro ?? consulta.erro,
  };
}
