CREATE TABLE links
(
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    code VARCHAR(32) NOT NULL,
    url VARCHAR NOT NULL,
    created_datetime TIMESTAMPTZ NOT NULL,
    CONSTRAINT pk_links PRIMARY KEY (id),
    CONSTRAINT uk_links_code UNIQUE (code)
);