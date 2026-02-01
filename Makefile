.PHONY: build deploy test clean logs

# Variables
FUNCTION_NAME = h2go-handler
BINARY_NAME = bootstrap
ZIP_NAME = deployment.zip

# Build for Lambda
build:
	@echo "Building..."
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(BINARY_NAME) ./cmd/lambda
	@echo "✅ Build complete"

# Package into zip
package: build
	@echo "Packaging..."
	zip $(ZIP_NAME) $(BINARY_NAME)
	@echo "✅ Package complete"

# Deploy to AWS
deploy: package
	@echo "Deploying..."
	aws lambda update-function-code \
		--function-name $(FUNCTION_NAME) \
		--zip-file fileb://$(ZIP_NAME)
	@echo "✅ Deployed successfully"

# Build and deploy
all: deploy
	@echo "✅ All done!"

# Run tests
test:
	go test ./... -v

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME) $(ZIP_NAME)

# View logs
logs:
	aws logs tail /aws/lambda/$(FUNCTION_NAME) --follow

# Test webhook verification
test-verify:
	@echo "Testing webhook verification..."
	@curl -s "$${API_URL}/prod/webhook?hub.mode=subscribe&hub.verify_token=$${VERIFY_TOKEN}&hub.challenge=test123"

# Test status endpoint
test-status:
	@echo "Testing status endpoint..."
	@curl -s "$${API_URL}/prod/status/$${PHONE}" | jq .

# Get dependencies
deps:
	go mod tidy
	go mod download