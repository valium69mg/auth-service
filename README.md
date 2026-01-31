# AUTH SERVICE

## Description

Auth service written in Go, with a Postgres database.

# Basic commands

1.- CREATE A MIGRATION
```bash
migrate create -ext sql -dir migrations create_users
```

2.- RUN MIGRATIONS
```bash
migrate -path ./migrations -database "postgres://auth:auth@localhost:5432/auth?sslmode=disable" up
```