MIGRATE=$(shell go env GOPATH)/bin/migrate
DB_URL=postgres://postgres:123456@localhost:15432/doctor_appointment_db?sslmode=disable

migrate-create:
	$(MIGRATE) create -ext sql -dir migrations -seq $(name)

migrate-up:
	$(MIGRATE) -path migrations -database "$(DB_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DB_URL)" down 1

migrate-version:
	$(MIGRATE) -path migrations -database "$(DB_URL)" version

migrate-force:
	$(MIGRATE) -path migrations -database "$(DB_URL)" force $(version)