-- Table: public.worker_block_rewards

-- DROP TABLE IF EXISTS public.worker_block_rewards;

CREATE TABLE IF NOT EXISTS public.worker_block_rewards
(
    id BIGSERIAL PRIMARY KEY,
    server_id character varying(32) COLLATE pg_catalog."default" NOT NULL,
    coin_id bigint NOT NULL,
    block_id bigint NOT NULL,
    wallet_id bigint NOT NULL,
    worker_id bigint NOT NULL,
    amount numeric(20,10) NOT NULL DEFAULT '0'::numeric,
    percent numeric(12,10) NOT NULL DEFAULT '0'::numeric,
    created_at timestamp(0) without time zone
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS public.worker_block_rewards
    OWNER to p1pool;
-- Index: worker_block_rewards_block_id_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_block_id_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_block_id_index
    ON public.worker_block_rewards USING btree
        (block_id ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: worker_block_rewards_coin_id_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_coin_id_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_coin_id_index
    ON public.worker_block_rewards USING btree
        (coin_id ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: worker_block_rewards_created_at_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_created_at_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_created_at_index
    ON public.worker_block_rewards USING btree
        (created_at ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: worker_block_rewards_server_id_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_server_id_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_server_id_index
    ON public.worker_block_rewards USING btree
        (server_id COLLATE pg_catalog."default" ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: worker_block_rewards_wallet_id_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_wallet_id_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_wallet_id_index
    ON public.worker_block_rewards USING btree
        (wallet_id ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: worker_block_rewards_worker_id_index

-- DROP INDEX IF EXISTS public.worker_block_rewards_worker_id_index;

CREATE INDEX IF NOT EXISTS worker_block_rewards_worker_id_index
    ON public.worker_block_rewards USING btree
        (worker_id ASC NULLS LAST)
    TABLESPACE pg_default;