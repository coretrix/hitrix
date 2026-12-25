export GO111MODULE=on

format-check: ## Format the code and run linters
	@if test ! -e ./bin/golangci-lint; then \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b ./bin v2.16.0; \
	fi
	@status=0; \
	./bin/golangci-lint run --fix || status=1; \
	$(MAKE) security || status=1; \
	exit $$status

test-cover: ## Run tests with coverage
	@go install github.com/ory/go-acc@latest
	@go-acc ./... --output=coverage.out --covermode=atomic -- -race -p 1

hitrix:
	./example/docker/services.sh hitrix

.PHONY: format-check security

security: ## Scan dependencies and compiled tests for known vulnerabilities
	@GOBIN="$(CURDIR)/bin" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	@mkdir -p ./bin/security
	@packages="$$(go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./...)" || exit 1; \
	status=0; \
	./bin/govulncheck -scan=module || status=1; \
	for package in $$packages; do \
		binary="./bin/security/$$(printf '%s' "$$package" | tr / _).test"; \
		if go test -c -o "$$binary" "$$package"; then \
			./bin/govulncheck -mode=binary "$$binary" || status=1; \
		else \
			status=1; \
		fi; \
	done; \
	exit $$status
