.PHONY: build test run css vendor assets tidy

build:
	go build ./cmd/meldbox

test:
	go test ./...

run:
	go run ./cmd/meldbox

css:
	npm run build:css

vendor:
	npm run vendor

assets: vendor css

tidy:
	go mod tidy
