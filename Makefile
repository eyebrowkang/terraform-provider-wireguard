TFPLUGINDOCS := go tool -modfile=tools/go.mod tfplugindocs

.PHONY: build test testacc lint docs

build:
	go build ./...

# Unit tests. Acceptance tests skip themselves unless TF_ACC is set.
test:
	go test ./...

# Acceptance tests: they run Terraform, the one on the PATH.
testacc:
	TF_ACC=1 go test ./...

lint:
	golangci-lint run

# Regenerates docs/index.md, docs/resources and docs/functions from the schema and examples/.
docs:
	terraform fmt -recursive examples/
	$(TFPLUGINDOCS) generate --provider-name wireguard
	$(TFPLUGINDOCS) validate --provider-name wireguard
