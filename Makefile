.PHONY: test test-shortener test-analytics test-frontend integration load lint compose-up compose-down

test: test-shortener test-analytics test-frontend

test-shortener:
	cd services/shortener && go test ./...

test-analytics:
	cd services/analytics && go test ./...

test-frontend:
	cd frontend && npm test

integration:
	cd tests/integration && go test ./...

load:
	k6 run tests/load/redirects.js

lint:
	cd services/shortener && golangci-lint run ./...
	cd services/analytics && golangci-lint run ./...
	cd frontend && npx eslint src/

compose-up:
	docker compose up --build

compose-down:
	docker compose down -v
