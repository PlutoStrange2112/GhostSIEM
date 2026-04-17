SHELL := /bin/bash
PROJECT_ID ?= ghosttech-gosiem
REGION     ?= us-east1
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS    := -X github.com/ghosttechconsulting/gosiem/pkg/version.Version=$(VERSION) \
              -X github.com/ghosttechconsulting/gosiem/pkg/version.Commit=$(COMMIT) \
              -X github.com/ghosttechconsulting/gosiem/pkg/version.BuildTime=$(BUILD_TIME)

.PHONY: all build build-server build-agent clean test lint fmt vet \
        docker-server docker-agent docker-push \
        tf-init tf-plan tf-apply tf-destroy \
        migrate dev

all: build

build: build-server build-agent

build-server:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/gosiem-server ./cmd/server

build-agent:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/gosiem-agent ./cmd/agent

clean:
	rm -rf bin/

test:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	goimports -w .

vet:
	go vet ./...

# Docker targets
docker-server:
	docker build -f Dockerfile -t $(REGION)-docker.pkg.dev/$(PROJECT_ID)/gosiem/server:$(VERSION) .

docker-agent:
	docker build -f Dockerfile.agent -t $(REGION)-docker.pkg.dev/$(PROJECT_ID)/gosiem/agent:$(VERSION) .

docker-push: docker-server docker-agent
	docker push $(REGION)-docker.pkg.dev/$(PROJECT_ID)/gosiem/server:$(VERSION)
	docker push $(REGION)-docker.pkg.dev/$(PROJECT_ID)/gosiem/agent:$(VERSION)

# Terraform targets
tf-init:
	cd terraform/environments/$(ENV) && terraform init

tf-plan:
	cd terraform/environments/$(ENV) && terraform plan -var-file=terraform.tfvars

tf-apply:
	cd terraform/environments/$(ENV) && terraform apply -var-file=terraform.tfvars

tf-destroy:
	cd terraform/environments/$(ENV) && terraform destroy -var-file=terraform.tfvars

# Database migrations
migrate:
	go run ./scripts/migrate/main.go

# Local dev with docker-compose
dev:
	docker compose -f docker-compose.dev.yml up --build

# Generate TLS certs for local dev
gen-dev-certs:
	mkdir -p certs
	openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-384 -days 365 \
		-keyout certs/server.key -out certs/server.crt -nodes \
		-subj "/CN=localhost" -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
	openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-384 -days 365 \
		-keyout certs/ca.key -out certs/ca.crt -nodes -subj "/CN=GhostTech-CA"
