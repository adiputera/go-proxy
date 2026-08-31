CREATE TABLE proxy_globals (
    id                 SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    connect_timeout_ms INTEGER NOT NULL DEFAULT 5000,
    read_timeout_ms    INTEGER NOT NULL DEFAULT 30000,
    forward_headers    TEXT[]  NOT NULL DEFAULT ARRAY[]::TEXT[],
    strip_headers      TEXT[]  NOT NULL DEFAULT ARRAY[]::TEXT[]
);

CREATE TABLE proxy_auth (
    code          VARCHAR(64)  PRIMARY KEY,
    auth_type     VARCHAR(31)  NOT NULL,
    url           TEXT,
    client_id     TEXT,
    client_secret TEXT,
    scope         TEXT,
    grant_type    TEXT,
    oauth2_type   VARCHAR(16),
    username      TEXT,
    password      TEXT
);

CREATE TABLE proxy_backends (
    id                 VARCHAR(64) PRIMARY KEY,
    base_url           TEXT NOT NULL,
    connect_timeout_ms INTEGER,
    read_timeout_ms    INTEGER,
    auth_code          VARCHAR(64) REFERENCES proxy_auth(code)
);

CREATE TABLE proxy_routes (
    id         VARCHAR(128) PRIMARY KEY,
    source     TEXT NOT NULL,
    target     TEXT NOT NULL,
    backend_id VARCHAR(64) NOT NULL REFERENCES proxy_backends(id),
    methods    TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    produces   TEXT
);

CREATE TABLE proxy_route_transforms (
    id        BIGSERIAL PRIMARY KEY,
    route_id  VARCHAR(128) NOT NULL REFERENCES proxy_routes(id) ON DELETE CASCADE,
    ordinal   INTEGER NOT NULL,
    from_ref  TEXT NOT NULL,
    to_ref    TEXT,
    UNIQUE (route_id, ordinal)
);

CREATE INDEX idx_proxy_backends_source ON proxy_backends(id);
CREATE INDEX idx_proxy_backends_auth_code ON proxy_backends(auth_code);
CREATE INDEX idx_proxy_routes_source ON proxy_routes(source);
CREATE INDEX idx_proxy_routes_backend_id ON proxy_routes(backend_id);
CREATE INDEX idx_proxy_route_transforms_route_id ON proxy_route_transforms(route_id);
