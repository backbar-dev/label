.PHONY: check ci generate

## check: the brand pack contract and the colour method's tests.
check:
	go vet ./...
	go test ./...

## generate: rewrite every version 2 pack's brand.css from its brand.yaml, and
## the Backbar pack's illustrations from package illus.
generate:
	go run ./cmd/packgen .
	go run ./cmd/illusgen

## ci: everything CI runs, on this computer: formatting, the checks, and
## the version 2 packs' brand.css and the illustrations matching a fresh generation.
ci: check
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "Run gofmt -w ." >&2; exit 1; }
	go run ./cmd/packgen . >/dev/null
	go run ./cmd/illusgen >/dev/null
	@git diff --exit-code -- brands || { echo "make generate changed brands/ above. Commit the result." >&2; exit 1; }
