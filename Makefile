.PHONY: test test-cover test-verbose test-integration build run-demo clean docker-up docker-down build-lambda build-lambda-projector build-lambdas synth deploy deploy-api deploy-projections

# Run unit tests (excludes integration tests)
test:
	go test ./...

# Run tests with coverage
test-cover:
	go test -cover ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Run integration tests (requires DynamoDB Local running)
test-integration:
	go test -tags=integration -v ./...

# Run all tests including integration
test-all: docker-up
	sleep 2
	go test -tags=integration -v ./...

# Run tests with coverage report
test-coverage-report:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Build the demo application
build:
	go build -o bin/demo ./cmd/demo

# Run the demo application
run-demo:
	go run ./cmd/demo

# Start DynamoDB Local
docker-up:
	docker-compose up -d

# Stop DynamoDB Local
docker-down:
	docker-compose down

# Clean build artifacts
clean:
	rm -rf bin/ dist/ coverage.out coverage.html

# Install dependencies
deps:
	go mod tidy

# Build API Lambda for AWS (ARM64 Linux)
build-lambda:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/lambda/api/bootstrap ./cmd/lambda/api

# Build Projector Lambda for AWS (ARM64 Linux)
build-lambda-projector:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/lambda/projector/bootstrap ./cmd/lambda/projector

# Build Onboarding Lambda for AWS (ARM64 Linux)
build-lambda-onboarding:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/lambda/onboarding/bootstrap ./cmd/lambda/onboarding

# Build Verify Lambda for AWS (ARM64 Linux)
build-lambda-verify:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/lambda/verify/bootstrap ./cmd/lambda/verify

# Build all Lambdas
build-lambdas: build-lambda build-lambda-projector build-lambda-onboarding build-lambda-verify

# Build Lambda for local testing (native architecture)
build-lambda-local:
	go build -o dist/lambda/api/bootstrap ./cmd/lambda/api

# DEPLOY_ENV controls which environment to target: staging (default) or production
DEPLOY_ENV ?= staging

# CDK synth (validate CloudFormation)
synth: build-lambdas
	cd infrastructure && DEPLOY_ENV=$(DEPLOY_ENV) npm run synth

# Deploy all stacks to AWS
deploy: build-lambdas
	cd infrastructure && DEPLOY_ENV=$(DEPLOY_ENV) npx cdk deploy --all --require-approval never

# Deploy API stack only
deploy-api: build-lambda
	cd infrastructure && DEPLOY_ENV=$(DEPLOY_ENV) npx cdk deploy EventSourcingFinance-$(DEPLOY_ENV)-Api

# Deploy Projections stack only
deploy-projections: build-lambda-projector
	cd infrastructure && DEPLOY_ENV=$(DEPLOY_ENV) npx cdk deploy EventSourcingFinance-$(DEPLOY_ENV)-Projections
