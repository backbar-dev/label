.PHONY: check ci generate doctor

## doctor: compare the local tools with the versions this checkout uses.
doctor:
	@bash scripts/doctor.sh

# Chrome runs on the Linux x64 runner. Elsewhere set CHROME to the browser path.
## check: the brand pack contract and the colour method's tests.
check:
	go vet ./...
	go test ./...
	@if [ "$$RUNNER_OS/$$RUNNER_ARCH" = Linux/X64 ] || [ -n "$$CHROME" ]; then sh testdata/navigation.sh; fi

## generate: rewrite every version 2 pack's brand.css from its brand.yaml.
generate:
	go run ./cmd/packgen .

## ci: everything CI runs, on this computer: formatting, the checks, and
## the version 2 packs' brand.css matching a fresh generation.
ci: check
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "Run gofmt -w ." >&2; exit 1; }
	go run ./cmd/packgen . >/dev/null
	@git diff --exit-code -- brands || { echo "make generate changed brands/ above. Commit the result." >&2; exit 1; }
