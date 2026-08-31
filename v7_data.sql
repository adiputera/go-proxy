INSERT INTO proxy_backends (id, base_url, connect_timeout_ms, read_timeout_ms)
VALUES ('self-api', 'http://localhost:8080', 5000, 30000)
ON CONFLICT DO NOTHING;

INSERT INTO proxy_routes (id, source, target, backend_id, methods, produces) VALUES
    ('self-header-rename',      '/legacy-header-rename',      '/test/echo', 'self-api', ARRAY['GET'],  NULL),
    ('self-header-to-query',    '/legacy-header-to-query',    '/test/echo', 'self-api', ARRAY['GET'],  NULL),
    ('self-query-to-header',    '/legacy-query-to-header',    '/test/echo', 'self-api', ARRAY['GET'],  NULL),
    ('self-header-drop',        '/legacy-header-drop',        '/test/echo', 'self-api', ARRAY['GET'],  NULL),
    ('self-header-to-body',     '/legacy-header-to-body',     '/test/echo', 'self-api', ARRAY['POST'], 'application/json')
ON CONFLICT DO NOTHING;

INSERT INTO proxy_route_transforms (route_id, ordinal, from_ref, to_ref) VALUES
    ('self-header-rename',   0, 'header:X-Legacy-Auth',    'header:Authorization'),
    ('self-header-to-query', 0, 'header:X-Trace',          'query:trace_id'),
    ('self-query-to-header', 0, 'query:api_key',           'header:X-Api-Key'),
    ('self-header-drop',     0, 'header:X-Internal-Debug', NULL),
    ('self-header-to-body',  0, 'header:X-Trace',          'body:/trace')
ON CONFLICT DO NOTHING;
