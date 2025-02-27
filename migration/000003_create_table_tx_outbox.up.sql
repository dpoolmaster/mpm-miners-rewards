CREATE TABLE  IF NOT EXISTS public.tx_outbox (
    id BIGSERIAL PRIMARY KEY,
    aggregate_id bigint NOT NULL, -- Идентификатор сущности (например, заказа)
    aggregate_type character varying(128) NOT NULL, -- Тип сущности (например, "Order")
    event_type character varying(128) NOT NULL, -- Тип события (например, "ORDER_CREATED")
    payload JSONB NOT NULL, -- Данные события в формате JSON
    created_at TIMESTAMP without time zone DEFAULT NOW(), -- Время создания события
    processed_at TIMESTAMP without time zone NULL, -- Время обработки события (NULL = ещё не обработано)
    status character varying(128) DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PROCESSING', 'PROCESSED', 'FAILED')) -- Статус обработки
);
