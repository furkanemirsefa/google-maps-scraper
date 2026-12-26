APP_NAME := google_maps_scraper
VERSION := 1.33.0
VERSION_LDFLAGS := -X github.com/gosom/google-maps-scraper/runner.releaseVersion=v$(VERSION)

default: help

# generate help info from comments: thanks to https://marmelab.com/blog/2016/02/29/auto-documented-makefile.html
help: ## help information about make commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

vet: ## runs go vet
	go vet ./...

format: ## runs go fmt
	gofmt -s -w .

test-agent-skill: ## tests the bundled AI agent workflow
	node --test skills/google-maps-scraper/scripts/*.test.mjs
	bash skills/google-maps-scraper/scripts/helpers_test.sh

test: test-agent-skill ## runs the unit tests
	go test -v -race -timeout 5m ./...

test-cover: ## outputs the coverage statistics
	go test -v -race -timeout 5m ./... -coverprofile coverage.out
	go tool cover -func coverage.out
	rm coverage.out

test-cover-report: ## an html report of the coverage statistics
	go test -v ./... -covermode=count -coverpkg=./... -coverprofile coverage.out
	go tool cover -html coverage.out -o coverage.html
	open coverage.html

vuln: ## runs vulnerability checks
	go tool govulncheck -C . -show verbose -format text -scan symbol ./...

lint: ## runs the linter
	go tool golangci-lint -v run ./...

cross-compile: ## cross compiles the application
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME)-${VERSION}-linux-amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME)-${VERSION}-linux-arm64
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME)-${VERSION}-darwin-amd64
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME)-${VERSION}-darwin-arm64
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME)-${VERSION}-windows-amd64.exe

release-checksums: ## generates checksums for existing binaries of VERSION; upload manually with the release
	cd bin && if command -v sha256sum >/dev/null 2>&1; then sha256sum $(APP_NAME)-$(VERSION)-* > checksums.txt; else shasum -a 256 $(APP_NAME)-$(VERSION)-* > checksums.txt; fi

build: ## builds the application (default: playwright)
	go build -ldflags="$(VERSION_LDFLAGS)" -o bin/$(APP_NAME) .

docker: ## builds docker image with playwright (default)
	docker build -t $(APP_NAME):$(VERSION) .

# --- SaaS targets ---

build-saas: ## builds the SaaS binary (API server, worker, admin)
	go build -o bin/gmapssaas ./cmd/gmapssaas/

docker-saas: ## builds docker image for SaaS
	docker build -f Dockerfile.saas -t gmapssaas:$(VERSION) .

SAAS_IMAGE ?= ghcr.io/gosom/google-maps-scraper-saas:latest

saas-docker-push: docker-saas ## builds and pushes the SaaS docker image
	docker tag gmapssaas:$(VERSION) $(SAAS_IMAGE)
	docker push $(SAAS_IMAGE)

# Privileged mounts for `make provision` are opt-in (same variables as PROVISION):
#   GMAPSSAAS_MOUNT_DOCKER_SOCKET=1  mount the Docker socket (root-equivalent host
#                                    access); only needed to build/push an image.
#   GMAPSSAAS_MOUNT_SSH=1            mount ~/.ssh read-only for VPS private keys.
GMAPSSAAS_MOUNT_DOCKER_SOCKET ?= 0
GMAPSSAAS_MOUNT_SSH ?= 0
PROVISION_MOUNTS := \
	$(if $(filter 1,$(GMAPSSAAS_MOUNT_DOCKER_SOCKET)),-v /var/run/docker.sock:/var/run/docker.sock) \
	$(if $(filter 1,$(GMAPSSAAS_MOUNT_SSH)),-v "$(HOME)/.ssh:/root/.ssh:ro")

.PHONY: provision
provision: ## run the provisioning wizard via Docker; opt in with GMAPSSAAS_MOUNT_DOCKER_SOCKET=1 / GMAPSSAAS_MOUNT_SSH=1
	@if [ "$(GMAPSSAAS_MOUNT_DOCKER_SOCKET)" = "1" ]; then echo "Warning: mounting the Docker socket gives the container root-equivalent control of the host Docker daemon"; else echo "Docker socket not mounted: decline 'build and push' and use an existing image, or rerun with GMAPSSAAS_MOUNT_DOCKER_SOCKET=1"; fi
	@if [ "$(GMAPSSAAS_MOUNT_SSH)" = "1" ]; then echo "Warning: mounting $(HOME)/.ssh read-only exposes your SSH private keys to the container"; else echo "SSH directory not mounted: rerun with GMAPSSAAS_MOUNT_SSH=1 for VPS deploys using a key in ~/.ssh"; fi
	docker run --rm -it \
	  -v "$(HOME)/.gmapssaas:/root/.gmapssaas" \
	  $(PROVISION_MOUNTS) \
	  gmapssaas:$(VERSION) provision

saas-dev: ## start SaaS development environment (postgres + migrations + admin user + hot reload)
	@docker compose -f docker-compose.saas.yaml up -d postgres
	@echo "Waiting for postgres..."
	@until docker compose -f docker-compose.saas.yaml exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done
	@echo "Running migrations..."
	@sql-migrate up -config=migrations/dbconfig.yml
	@echo "Creating admin user..."
	@go run ./cmd/gmapssaas admin create-user -u admin -p '1234#abcd'
	@echo "Starting server with hot reload on :8080..."
	@air

saas-dev-stop: ## stop SaaS development environment
	@docker compose -f docker-compose.saas.yaml down

saas-dev-reset: ## reset SaaS development environment (drops all data)
	@docker compose -f docker-compose.saas.yaml down -v

saas-run-server: ## run the SaaS API server locally
	@go run ./cmd/gmapssaas serve

saas-run-worker: ## run the SaaS worker locally
	@go run ./cmd/gmapssaas worker

saas-provision: ## run infrastructure provisioning wizard
	@go run ./cmd/gmapssaas provision

saas-migrate-up: ## run all pending SaaS database migrations
	@sql-migrate up -config=migrations/dbconfig.yml

saas-migrate-down: ## rollback the last SaaS migration
	@sql-migrate down -config=migrations/dbconfig.yml -limit=1

saas-migrate-status: ## show SaaS migration status
	@sql-migrate status -config=migrations/dbconfig.yml

saas-migrate-new: ## create a new SaaS migration (usage: make saas-migrate-new name=xxx)
	@if [ -z "$(name)" ]; then echo "Error: name required. Usage: make saas-migrate-new name=xxx"; exit 1; fi
	@sql-migrate new -config=migrations/dbconfig.yml $(name)

saas-gen: ## regenerate swagger docs for the SaaS API
	@swag init -g api/doc.go -o api/docs

gen: saas-gen ## generate swagger docs

saas-psql: ## connect to SaaS development database
	PGPASSWORD=postgres psql -h localhost -p 5432 -U postgres gmapssaas

clean: ## clean build artifacts
	@rm -rf bin/ tmp/
