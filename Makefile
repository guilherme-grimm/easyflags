.PHONY: test generate check-generate

test:
	go test -race ./...

# Regenerate sqlc code for every connector that has a sqlc.yaml.
generate:
	go generate ./internal/storage/...

# Fails if generated code is out of date with schema.sql / query.sql.
check-generate:
	cd internal/storage/sqlite && sqlc diff
