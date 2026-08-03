.PHONY: dev check down logs

dev:
	go run .

check:
	go vet ./... && go test ./...

down:
	docker compose down --remove-orphans

logs:
	docker compose logs --follow backend
