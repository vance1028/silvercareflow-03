DATABASE_URL ?= postgres://eldercare:eldercare@localhost:5432/eldercare_coordination?sslmode=disable

.PHONY: test race vet build run compose-up compose-down measure

test:
	DATABASE_URL=$(DATABASE_URL) go test ./... -count=1

race:
	DATABASE_URL=$(DATABASE_URL) go test -race ./... -count=1

vet:
	go vet ./...

build:
	go build ./...

run:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/server

compose-up:
	docker compose up -d postgres

compose-down:
	docker compose down

measure:
	go run ../../.agents/skills/go-base-project-create/scripts/measure_project.go -root . -enforce
