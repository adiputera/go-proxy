-- name: GetGlobals :one
SELECT * FROM proxy_globals WHERE id = 1;

-- name: GetBackendsWithAuth :many
SELECT 
    b.id, b.base_url, b.connect_timeout_ms, b.read_timeout_ms, b.auth_code,
    a.auth_type, a.url, a.client_id, a.client_secret, a.scope, a.grant_type, a.oauth2_type, a.username, a.password
FROM proxy_backends b
LEFT JOIN proxy_auth a ON b.auth_code = a.code;

-- name: GetRoutes :many
SELECT * FROM proxy_routes;

-- name: GetRouteTransforms :many
SELECT * FROM proxy_route_transforms ORDER BY route_id, ordinal;
