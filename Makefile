db_create:
	createdb scheduler -U postgres -W

db_drop:
	dropdb scheduler -U postgres -W

migrate_create:
	migrate create -ext sql -dir repo/migrations -seq $(name)

migrate_up:
	migrate -path repo/migrations -database "postgres://postgres:password@localhost:5432/scheduler?sslmode=disable" up

migrate_down:
	migrate -path repo/migrations -database "postgres://postgres:password@localhost:5432/scheduler?sslmode=disable" down
