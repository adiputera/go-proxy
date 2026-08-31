#!/bin/bash
set -e

export PGPASSWORD=postgres

echo "Inserting SQL seeds..."
for sqlfile in V4__seed_body_transforms V6__seed_integration_test_routes V8__seed_secure_route V10__seed_redirect_routes; do
    psql -U postgres -h localhost -d proxy_db -f java-proxy/src/main/resources/db/migration/local/${sqlfile}.sql
done

echo "Starting proxy server in background..."
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/proxy_db"
go run cmd/proxy/main.go &
PROXY_PID=$!
sleep 3

echo "\n--- V4: Body Rename ---"
curl -s -X POST -H "Content-Type: application/json" -d '{"username":"bob","password":"123"}' http://localhost:8080/legacy-body-rename | jq '{body: .receivedBody}'

echo "\n--- V4: Body Wrap ---"
curl -s -X POST -H "Content-Type: application/json" -d '{"foo":"bar"}' http://localhost:8080/legacy-body-wrap | jq '{body: .receivedBody}'

echo "\n--- V4: Body Unwrap ---"
curl -s -X POST -H "Content-Type: application/json" -d '{"payload":{"foo":"bar"}}' http://localhost:8080/legacy-body-unwrap | jq '{body: .receivedBody}'

echo "\n--- V4: Body Drop ---"
curl -s -X POST -H "Content-Type: application/json" -d '{"debug":"info", "keep":"me"}' http://localhost:8080/legacy-body-drop | jq '{body: .receivedBody}'

echo "\n--- V6: Query to Path ---"
curl -s "http://localhost:8080/legacy-query-to-path?id=55" | jq '{path: .path, pathId: .pathId}'

echo "\n--- V6: Body to Path ---"
curl -s -X POST -H "Content-Type: application/json" -d '{"id":"99"}' http://localhost:8080/legacy-body-to-path | jq '{path: .path, pathId: .pathId}'

echo "\n--- V6: Path to Query ---"
curl -s "http://localhost:8080/legacy-path-to-query/hello" | jq '{path: .path, query: .query}'

echo "\n--- V8: Secure Route ---"
curl -s -H "X-Legacy-Auth: mytoken" http://localhost:8080/legacy-secure | jq .

echo "\n--- V10: Redirect Internal ---"
curl -s -i "http://localhost:8080/legacy-redirect-internal" | head -n 10

echo "\n--- V10: Redirect External ---"
curl -s -i "http://localhost:8080/legacy-redirect-external" | head -n 10

echo "\nKilling proxy..."
kill $PROXY_PID
