import { useEffect, useState } from 'react';
import { admin } from '@viex/api';
import { dataBr, nomeCategoria, podeAprovar, textoPendencias, type FotoDocumento, type Motorista } from '@viex/dominio';

import { Selo } from '../componentes';

/** Célula "Documentos": completo ou o que falta, e o botão para conferir. */
export function CelulaDocumentos({ motorista, aoConferir }: { motorista: Motorista; aoConferir: () => void }) {
  const completo = motorista.pendencias.length === 0;
  return (
    <div className="documentos">
      {completo ? <Selo texto="Completo" tom="sucesso" /> : <small className="suave" title={textoPendencias(motorista.pendencias)}>
        {motorista.pendencias.length > 2 ? `Faltam ${motorista.pendencias.length} itens` : textoPendencias(motorista.pendencias)}
      </small>}
      <button className="botao botao-pequeno botao-secundario" onClick={aoConferir}>Conferir</button>
    </div>
  );
}

/** Janela com os dados e as fotos de CNH e CRLV, para o admin conferir antes de aprovar. */
export function ConferirCadastro({ motorista, ocupado, aoAprovar, aoFechar }: {
  motorista: Motorista;
  ocupado: boolean;
  aoAprovar: () => void;
  aoFechar: () => void;
}) {
  const cadastro = motorista.cadastro;
  useEffect(() => {
    const fechar = (evento: KeyboardEvent) => evento.key === 'Escape' && aoFechar();
    window.addEventListener('keydown', fechar);
    return () => window.removeEventListener('keydown', fechar);
  }, [aoFechar]);

  return (
    <div className="fundo-janela" onClick={aoFechar}>
      <div className="janela" role="dialog" aria-modal="true" aria-label={`Cadastro de ${motorista.nome}`} onClick={(evento) => evento.stopPropagation()}>
        <div className="janela-topo">
          <div>
            <p className="rotulo">{nomeCategoria(motorista.categoria)}</p>
            <h2>{motorista.nome}</h2>
          </div>
          <button className="botao botao-pequeno botao-secundario" onClick={aoFechar}>Fechar</button>
        </div>

        {motorista.pendencias.length > 0 && <p className="erro">{textoPendencias(motorista.pendencias)}. Só dá para aprovar com tudo enviado.</p>}

        <dl className="dados-cadastro">
          <dt>CPF</dt><dd>{cadastro.cpf ? cadastro.cpf.replace(/(\d{3})(\d{3})(\d{3})(\d{2})/, '$1.$2.$3-$4') : '—'}</dd>
          <dt>Veículo</dt><dd>{cadastro.placa ? `${cadastro.marca} ${cadastro.modelo}, ${cadastro.cor}, ${cadastro.ano}` : '—'}</dd>
          <dt>Placa</dt><dd>{cadastro.placa || '—'}</dd>
          <dt>CNH</dt><dd>{cadastro.cnhNumero ? `${cadastro.cnhNumero} · categoria ${cadastro.cnhCategoria}` : '—'}</dd>
          <dt>Validade</dt><dd>{dataBr(cadastro.cnhValidade) || '—'}</dd>
          <dt>EAR</dt><dd>{cadastro.cnhNumero ? (cadastro.cnhEar ? 'Sim, exerce atividade remunerada' : 'Não') : '—'}</dd>
        </dl>

        <div className="fotos-documentos">
          <FotoDoDocumento motoristaId={motorista.id} foto="cnh" titulo="CNH" enviada={cadastro.temFotoCnh} />
          <FotoDoDocumento motoristaId={motorista.id} foto="crlv" titulo="CRLV" enviada={cadastro.temFotoCrlv} />
        </div>

        <p className="nota">Confira se o nome, o CPF, a placa e a validade das fotos batem com os dados acima.</p>
        {!motorista.aprovado && (
          <button className="botao" disabled={ocupado || !podeAprovar(motorista)} onClick={aoAprovar}>Aprovar motorista</button>
        )}
      </div>
    </div>
  );
}

function FotoDoDocumento({ motoristaId, foto, titulo, enviada }: { motoristaId: string; foto: FotoDocumento; titulo: string; enviada: boolean }) {
  const [url, setUrl] = useState<string | null>(null);
  const [erro, setErro] = useState<string | null>(null);

  useEffect(() => {
    if (!enviada) return;
    let endereco: string | null = null;
    let ativo = true;
    admin.fotoMotorista(motoristaId, foto)
      .then((imagem) => {
        if (!ativo) return;
        endereco = URL.createObjectURL(imagem);
        setUrl(endereco);
      })
      .catch((falha: Error) => ativo && setErro(falha.message));
    return () => {
      ativo = false;
      if (endereco) URL.revokeObjectURL(endereco);
    };
  }, [motoristaId, foto, enviada]);

  return (
    <figure className="foto-documento">
      <figcaption>{titulo}</figcaption>
      {!enviada ? <span className="suave">Ainda não enviada</span>
        : erro ? <span className="texto-alerta">{erro}</span>
        : url ? <a href={url} target="_blank" rel="noreferrer"><img src={url} alt={`Foto da ${titulo}`} /></a>
        : <span className="suave">Carregando…</span>}
    </figure>
  );
}
