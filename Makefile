.PHONY: test backend frontend dev golden demo app docs docs-build price-check screenshots demo-videos smoke
test:            ## run every test
	cd backend && go vet ./... && go test -race -count=1 ./...
	cd frontend && npm run lint && npm test && npm run build
golden:          ## regenerate compiler golden files after an intended change
	cd backend && go test ./compiler/azure -update
azure-enums:     ## regenerate the fixed pick lists from the go-azure-sdk packages azurerm uses (ARGS=4.81.0 after a bump)
	scripts/azure-enums.sh $(ARGS)

price-check:     ## price one of each resource against Azure's live price list (ARGS="-region eastus -currency USD")
	cd backend && go run ./cmd/pricecheck $(ARGS)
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

docs:            ## preview the docs site at http://127.0.0.1:8000 (pip install -r docs/requirements.txt)
	mkdocs serve

docs-build:      ## build the docs site strictly, as CI does
	mkdocs build --strict

lockfiles:       ## regenerate the shipped provider lock files (needs network; tofu and/or terraform installed)
	scripts/lockfiles.sh

diagrams:        ## redraw the docs' SVG diagrams (light and dark) from scripts/docs-diagrams/make.py
	python3 scripts/docs-diagrams/make.py

smoke: backend ## open the app in Chrome (demo mode) and fail on any page error (needs: pip install playwright)
	python3 scripts/smoke/smoke.py

screenshots: backend ## retake the docs screenshots in demo mode (needs: pip install playwright pillow && python3 -m playwright install chromium)
	python3 scripts/docs-screenshots/shoot.py

demo-videos: backend ## record the demo video scenes into build/videos/ (needs what screenshots needs, plus ffmpeg)
	python3 scripts/demo-videos/record.py
