run:
	go run ./cmd/server

test:
	go test ./... -v

test-integration:
	go test -tags=integration ./repository/postgres/... -v

swagger:
	swag init -g cmd/server/main.go --output docs

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
