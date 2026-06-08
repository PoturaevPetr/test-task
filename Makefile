.PHONY: test test-db-up

test-db-up:
	@docker compose up -d db
	@docker compose exec db psql -U hr -d postgres -tc \
		"SELECT 1 FROM pg_database WHERE datname = 'hr_test'" | grep -q 1 || \
		docker compose exec db psql -U hr -d postgres -c "CREATE DATABASE hr_test;"

test: test-db-up
	docker run --rm \
		--network test-task_default \
		-v "$(CURDIR)/backend:/app" \
		-w /app \
		-e TEST_DATABASE_URL=postgres://hr:hr@db:5432/hr_test?sslmode=disable \
		golang:1.22 \
		go test ./... -count=1 -v
