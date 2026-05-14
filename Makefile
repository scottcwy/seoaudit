GOLANGCI_LINT ?= $(shell go env GOPATH)/bin/golangci-lint

# Run the main server
run:
	go run -race cmd/server/main.go -c config.local
.PHONY: run

# Run tests
test:
	go test -race ./internal/...
.PHONY: test

# Run vet
vet:
	go vet ./internal/...
.PHONY: vet

# Run golangci-lint checks
lint:
	$(GOLANGCI_LINT) run ./...
.PHONY: lint

# Run golangci-lint checks with auto-fix
lint-fix:
	$(GOLANGCI_LINT) run --fix ./...
.PHONY: lint-fix

# Run docker compose
docker:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build
.PHONY: docker

# Clean Docker builder cache
clean:
	docker builder prune -f
.PHONY: clean

# Watch frontend files to run esbuild on any change
watch:
	esbuild ./web/css/style.css \
		--bundle \
		--outdir=./web/static \
		--public-path=/resources \
		--loader:.woff=file \
		--loader:.woff2=file \
		--loader:.ttf=file \
		--loader:.otf=file \
		--loader:.png=file \
		--watch
.PHONY: watch

# Run esbuild to compile the frontend files
front:
	esbuild ./web/css/style.css \
		--bundle \
		--minify \
		--outdir=./web/static \
		--public-path=/resources \
		--loader:.woff=file \
		--loader:.woff2=file \
		--loader:.ttf=file \
		--loader:.otf=file \
		--loader:.png=file
.PHONY: front
