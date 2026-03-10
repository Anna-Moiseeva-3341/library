include .env
export 

app-docker-up:
	docker compose up --build 

app-docker-down:
	docker compose down

app-up: 
	go run ./cmd/main.go

create-db-table:
	migrate -path migrations/ -database "$(DATABASE_URL)" up 