CREATE TABLE IF NOT EXISTS public.blocks
(
    id BIGSERIAL PRIMARY KEY,
    blockhash character varying(255) COLLATE pg_catalog."default" NOT NULL,
    server_id character varying(32) COLLATE pg_catalog."default" NOT NULL,
    coin_id bigint NOT NULL,
    worker_id bigint NOT NULL,
    wallet_id bigint NOT NULL,
    is_confirmed boolean NOT NULL,
    height bigint,
    from_group integer,
    to_group integer,
    nonce character varying(255) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    difficulty numeric(25,10) NOT NULL DEFAULT '0'::numeric,
    sharediff numeric(25,10) NOT NULL DEFAULT '0'::numeric,
    reward numeric(20,10) NOT NULL DEFAULT '0'::numeric,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    notation text COLLATE pg_catalog."default",
    blocktype character varying(128) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying,
    is_solo boolean NOT NULL DEFAULT false,
    total_round_diff numeric(25,10) NOT NULL DEFAULT '0'::numeric,
    effort numeric(25,10) NOT NULL DEFAULT '0'::numeric,
    reward_method character varying(16) COLLATE pg_catalog."default" NOT NULL DEFAULT ''::character varying
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS public.blocks
    OWNER to p1pool;
-- Index: blocks_blockhash_index

-- DROP INDEX IF EXISTS public.blocks_blockhash_index;

CREATE INDEX IF NOT EXISTS blocks_blockhash_index
    ON public.blocks USING btree
        (blockhash COLLATE pg_catalog."default" ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_coin_id_index

-- DROP INDEX IF EXISTS public.blocks_coin_id_index;

CREATE INDEX IF NOT EXISTS blocks_coin_id_index
    ON public.blocks USING btree
        (coin_id ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_created_at_index

-- DROP INDEX IF EXISTS public.blocks_created_at_index;

CREATE INDEX IF NOT EXISTS blocks_created_at_index
    ON public.blocks USING btree
        (created_at ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_is_confirmed_index

-- DROP INDEX IF EXISTS public.blocks_is_confirmed_index;

CREATE INDEX IF NOT EXISTS blocks_is_confirmed_index
    ON public.blocks USING btree
        (is_confirmed ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_is_solo_index

-- DROP INDEX IF EXISTS public.blocks_is_solo_index;

CREATE INDEX IF NOT EXISTS blocks_is_solo_index
    ON public.blocks USING btree
        (is_solo ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_reward_method_index

-- DROP INDEX IF EXISTS public.blocks_reward_method_index;

CREATE INDEX IF NOT EXISTS blocks_reward_method_index
    ON public.blocks USING btree
        (reward_method COLLATE pg_catalog."default" ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_server_id_index

-- DROP INDEX IF EXISTS public.blocks_server_id_index;

CREATE INDEX IF NOT EXISTS blocks_server_id_index
    ON public.blocks USING btree
        (server_id COLLATE pg_catalog."default" ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_type_index

-- DROP INDEX IF EXISTS public.blocks_type_index;

CREATE INDEX IF NOT EXISTS blocks_type_index
    ON public.blocks USING btree
        (blocktype COLLATE pg_catalog."default" ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_updated_at_index

-- DROP INDEX IF EXISTS public.blocks_updated_at_index;

CREATE INDEX IF NOT EXISTS blocks_updated_at_index
    ON public.blocks USING btree
        (updated_at ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_wallet_id_index

-- DROP INDEX IF EXISTS public.blocks_wallet_id_index;

CREATE INDEX IF NOT EXISTS blocks_wallet_id_index
    ON public.blocks USING btree
        (wallet_id ASC NULLS LAST)
    TABLESPACE pg_default;
-- Index: blocks_worker_id_index

-- DROP INDEX IF EXISTS public.blocks_worker_id_index;

CREATE INDEX IF NOT EXISTS blocks_worker_id_index
    ON public.blocks USING btree
        (worker_id ASC NULLS LAST)
    TABLESPACE pg_default;