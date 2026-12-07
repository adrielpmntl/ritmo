CREATE TABLE tarefas (
    id bigserial PRIMARY KEY,
    nome text NOT NULL,
    tipo text NOT NULL CHECK (tipo IN ('diaria', 'dias_fixos', 'unica')),
    registro text NOT NULL CHECK (registro IN ('fiz', 'quantidade')),
    unidade text,
    prazo date,
    concluida_em date,
    criada_em date NOT NULL,
    excluida_em timestamptz
);

CREATE TABLE dias_fixos_versoes (
    id bigserial PRIMARY KEY,
    tarefa_id bigint NOT NULL REFERENCES tarefas (id),
    dias smallint[] NOT NULL,
    vigente_desde date NOT NULL
);

CREATE TABLE metas (
    id bigserial PRIMARY KEY,
    tarefa_id bigint NOT NULL REFERENCES tarefas (id),
    tipo text NOT NULL CHECK (tipo IN ('mensal', 'longa')),
    valor numeric NOT NULL,
    data_inicial date,
    data_final date,
    valor_inicial numeric NOT NULL DEFAULT 0,
    vigente_desde date NOT NULL,
    vigente_ate date
);

CREATE TABLE registros (
    id bigserial PRIMARY KEY,
    tarefa_id bigint NOT NULL REFERENCES tarefas (id),
    data date NOT NULL,
    valor numeric NOT NULL,
    criado_em timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX dias_fixos_versoes_tarefa ON dias_fixos_versoes (tarefa_id);
CREATE INDEX metas_tarefa ON metas (tarefa_id);
CREATE INDEX registros_tarefa_data ON registros (tarefa_id, data);
