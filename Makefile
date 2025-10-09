.PHONY: lint
lint:
	@go vet ./...
	@go fmt ./...
	@go mod tidy

.PHONY: test
test: lint test_integration

.PHONY: test_integration
test_integration: start_infra
	@export $$(grep -v '^#' test/.env.integration | xargs) && go test ./internal/infrastructure/...
	@$(MAKE) stop_infra

.PHONY: start_infra
start_infra: stop_infra
	@docker compose -f test/docker-compose.integration.yml up --detach --wait --quiet-pull --force-recreate

.PHONY: stop_infra
stop_infra:
	@docker compose -f test/docker-compose.integration.yml down --remove-orphans

.PHONY: build
build: lint
	@go build -o kcl-aws-s3 ./pkg/plugin/api.go