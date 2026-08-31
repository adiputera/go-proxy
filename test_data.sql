INSERT INTO proxy_globals (id) VALUES (1) ON CONFLICT DO NOTHING;

INSERT INTO proxy_backends (id, base_url, connect_timeout_ms, read_timeout_ms)
VALUES ('self-proxy-test', 'http://localhost:8080', 5000, 30000)
ON CONFLICT DO NOTHING;

INSERT INTO proxy_routes (id, source, target, backend_id, methods)
VALUES ('route-1', '/api/products/{code}', '/test/products/{code}', 'self-proxy-test', '{"GET"}')
ON CONFLICT DO NOTHING;

INSERT INTO proxy_routes (id, source, target, backend_id, methods)
VALUES ('route-2', '/api/echo', '/test/echo', 'self-proxy-test', '{}')
ON CONFLICT DO NOTHING;
