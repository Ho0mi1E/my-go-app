postgres:
	docker run --name postgresLAT --network bank-network -p 5432:5432 -e POSTGRES_USER=root  -e POSTGRES_PASSWORD=secret -d postgres:latest
createdb:
	docker exec -it postgresLAT createdb --username=root --owner=root simple_bank
dropdb:
	docker exec -it postgresLAT dropdb simple_bank
migrateup:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose up
migratedown:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose down
migrateup1:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose up 1
migratedown1:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose down 1
sqlc:
	sqlc generate
test:
	go test -v -cover ./...
server:
	go run main.go
mock:
	mockgen -destination db/mock/store.go -package mockdb  github.com/cyril/simple_bank/db/sqlc Store 

.PHONY: postgres createdb dropdb migrateup migratedown sqlc test server mock migratedown1 migrateup1