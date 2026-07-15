CREATE TABLE redirect_records
(
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    code VARCHAR(32) NOT NULL,
    request_headers JSONB NOT NULL DEFAULT '{}'::JSONB,
    request_query_strings JSONB NOT NULL DEFAULT '{}'::JSONB,
    redirect_datetime TIMESTAMPTZ NOT NULL,
    CONSTRAINT pk_redirect_records PRIMARY KEY (id),
    CONSTRAINT fk_redirect_records_links_code FOREIGN KEY (code) REFERENCES public.links (code)
);