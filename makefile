start:
	@go run cmd/api/main.go
start-docker:
	@docker compose up --build 