import Modal from '../Modal/Modal'
import Confirmacao from '../Confirmacao/Confirmacao'
import type { FormaRegistro, Tarefa, TipoTarefa } from '../../api/tipos'
import { useModalTarefa } from './useModalTarefa'
import type { OpcaoMeta } from './useModalTarefa'
import './ModalTarefa.css'

interface Props {
  tarefa?: Tarefa
  onFechar: () => void
  onSalvo: () => void
}

const tipos: { valor: TipoTarefa; rotulo: string }[] = [
  { valor: 'diaria', rotulo: 'Diária' },
  { valor: 'dias_fixos', rotulo: 'Dias fixos' },
  { valor: 'unica', rotulo: 'Única' },
]

const registros: { valor: FormaRegistro; rotulo: string }[] = [
  { valor: 'fiz', rotulo: 'Fiz / não fiz' },
  { valor: 'quantidade', rotulo: 'Quantidade' },
]

const rotulosMeta: Record<OpcaoMeta, string> = {
  nenhuma: 'Sem meta',
  mensal: 'Mensal',
  longa: 'Longa',
}

const diasDaSemana = ['D', 'S', 'T', 'Q', 'Q', 'S', 'S']

export default function ModalTarefa({ tarefa, onFechar, onSalvo }: Props) {
  const {
    formulario,
    editando,
    erro,
    salvando,
    opcoesMeta,
    metaAtiva,
    confirmandoRemocao,
    hoje,
    atualizar,
    alternarDia,
    salvar,
    confirmarRemocao,
    cancelarRemocao,
  } = useModalTarefa(tarefa, onSalvo)

  return (
    <Modal titulo={editando ? 'Editar tarefa' : 'Nova tarefa'} onFechar={onFechar}>
      <form className="form-tarefa" onSubmit={salvar} noValidate>
        <label className="form-campo">
          <span className="form-rotulo">Nome</span>
          <input
            className="campo"
            value={formulario.nome}
            onChange={(evento) => atualizar('nome', evento.target.value)}
            autoFocus
          />
        </label>

        <div className="form-campo">
          <span className="form-rotulo">Tipo</span>
          <div className="opcoes">
            {tipos.map((opcao) => (
              <button
                type="button"
                key={opcao.valor}
                className={formulario.tipo === opcao.valor ? 'opcao ativa' : 'opcao'}
                onClick={() => atualizar('tipo', opcao.valor)}
                disabled={editando}
              >
                {opcao.rotulo}
              </button>
            ))}
          </div>
        </div>

        <div className="form-campo">
          <span className="form-rotulo">Registro</span>
          <div className="opcoes">
            {registros.map((opcao) => (
              <button
                type="button"
                key={opcao.valor}
                className={formulario.registro === opcao.valor ? 'opcao ativa' : 'opcao'}
                onClick={() => atualizar('registro', opcao.valor)}
                disabled={editando}
              >
                {opcao.rotulo}
              </button>
            ))}
          </div>
        </div>

        {formulario.registro === 'quantidade' && (
          <label className="form-campo">
            <span className="form-rotulo">Unidade</span>
            <input
              className="campo"
              placeholder="ex.: h, km, R$"
              value={formulario.unidade}
              onChange={(evento) => atualizar('unidade', evento.target.value)}
            />
          </label>
        )}

        {formulario.tipo === 'dias_fixos' && (
          <div className="form-campo">
            <span className="form-rotulo">Dias da semana</span>
            <div className="dias">
              {diasDaSemana.map((letra, indice) => (
                <button
                  type="button"
                  key={indice}
                  className={formulario.dias.includes(indice) ? 'dia ativo' : 'dia'}
                  onClick={() => alternarDia(indice)}
                >
                  {letra}
                </button>
              ))}
            </div>
          </div>
        )}

        {formulario.tipo === 'unica' && (
          <div className="form-campo">
            <span className="form-rotulo">Prazo (opcional)</span>
            <div className="form-linha">
              <input
                className="campo"
                type="date"
                min={hoje}
                value={formulario.prazo}
                onChange={(evento) => atualizar('prazo', evento.target.value)}
              />
              {formulario.prazo !== '' && (
                <button type="button" className="botao botao-pequeno" onClick={() => atualizar('prazo', '')}>
                  Remover prazo
                </button>
              )}
            </div>
          </div>
        )}

        {opcoesMeta.length > 0 && (
          <div className="form-campo">
            <span className="form-rotulo">Meta</span>
            <div className="opcoes">
              {opcoesMeta.map((opcao) => (
                <button
                  type="button"
                  key={opcao}
                  className={metaAtiva === opcao ? 'opcao ativa' : 'opcao'}
                  onClick={() => atualizar('metaTipo', opcao)}
                >
                  {rotulosMeta[opcao]}
                </button>
              ))}
            </div>
          </div>
        )}

        {metaAtiva !== 'nenhuma' && (
          <div className="form-meta">
            <label className="form-campo">
              <span className="form-rotulo">Valor da meta</span>
              <input
                className="campo"
                inputMode="decimal"
                value={formulario.metaValor}
                onChange={(evento) => atualizar('metaValor', evento.target.value)}
              />
            </label>
            {metaAtiva === 'longa' && (
              <>
                <div className="form-grade">
                  <label className="form-campo">
                    <span className="form-rotulo">Data inicial</span>
                    <input
                      className="campo"
                      type="date"
                      value={formulario.metaDataInicial}
                      onChange={(evento) => atualizar('metaDataInicial', evento.target.value)}
                    />
                  </label>
                  {formulario.tipo !== 'unica' && (
                    <label className="form-campo">
                      <span className="form-rotulo">Data final</span>
                      <input
                        className="campo"
                        type="date"
                        value={formulario.metaDataFinal}
                        onChange={(evento) => atualizar('metaDataFinal', evento.target.value)}
                      />
                    </label>
                  )}
                </div>
                <label className="form-campo">
                  <span className="form-rotulo">Valor inicial (opcional)</span>
                  <input
                    className="campo"
                    inputMode="decimal"
                    value={formulario.metaValorInicial}
                    onChange={(evento) => atualizar('metaValorInicial', evento.target.value)}
                  />
                </label>
              </>
            )}
          </div>
        )}

        {erro && <p className="erro">{erro}</p>}

        <div className="form-botoes">
          <button type="button" className="botao" onClick={onFechar}>
            Cancelar
          </button>
          <button type="submit" className="botao botao-principal" disabled={salvando}>
            Salvar
          </button>
        </div>
      </form>

      {confirmandoRemocao && (
        <Confirmacao
          mensagem="Remover o prazo também remove a meta. Continuar?"
          rotuloConfirmar="Continuar"
          onConfirmar={confirmarRemocao}
          onCancelar={cancelarRemocao}
        />
      )}
    </Modal>
  )
}
