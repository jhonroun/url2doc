setup:
	powershell -ExecutionPolicy Bypass -File scripts/bootstrap_render.ps1

run-render:
	powershell -ExecutionPolicy Bypass -File scripts/run_render.ps1

fmt:
	go fmt ./...

test:
	go test ./...

vet:
	go vet ./...

build:
	go build ./cmd/url2doc

smoke:
	go run ./cmd/url2doc --start https://example.com/docs

smoke-render-camoufox:
	powershell -ExecutionPolicy Bypass -File scripts/smoke_render_camoufox.ps1
