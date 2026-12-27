.PHONY: clean-gen generate

migrate-up:
	goose -dir migrations postgres "$(DATABASE_DSN)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_DSN)" down

generate:
	go run ./cmd/reset

clean-gen:
	find . -name "*_gen.go" -not -path "*/vendor/*" -delete

build:
	go build ./...

vet:
	go vet ./...
