.PHONY: test backend frontend dev golden demo app
test:            ## run every test
	cd backend && go vet ./... && go test -race -count=1 ./...
	cd frontend && npm run lint && npm test && npm run build
golden:          ## regenerate compiler golden files after an intended change
	cd backend && go test ./compiler/azure -update
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
backend:         ## build the sidecar
	cd backend && go build -ldflags "-X main.version=$(VERSION)" -o ../bin/rubixd ./cmd/rubixd
dev:             ## run the backend for local frontend work
	RUBIX_TOKEN=dev-token-change-me-0123 RUBIX_ORIGINS=http://localhost:5173 ./bin/rubixd
demo: backend    ## run the backend in demo mode (simulated deploys)
	RUBIX_TOKEN=dev-token-change-me-0123 RUBIX_ORIGINS=http://localhost:5173 ./bin/rubixd --demo
app: backend     ## build Rubix.app locally (named Rubix in the Dock) and open it
	cd frontend && npm run app:package
	@if [ "$$(uname)" = Darwin ]; then open "$$(ls -d frontend/release/mac*/Rubix.app | head -1)"; \
	else echo "Built: $$(ls -d frontend/release/*-unpacked)"; fi
