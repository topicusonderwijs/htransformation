.PHONY: default ci lint test yaegi_test vendor clean generate tidy spell vulncheck build

export GO111MODULE=on

default: spell lint build test

ci: tidy generate default vulncheck

lint:
	go tool -modfile=tools/go.mod goreleaser check
	go tool -modfile=tools/go.mod golangci-lint run

test:
	go test -race -cover ./...

yaegi_test:
	go tool -modfile=tools/go.mod yaegi test .

vendor:
	go mod vendor

clean:
	rm -rf ./vendor

generate:
	go generate ./...

tidy:
	go mod tidy
	cd tools && go mod tidy

spell:
	go tool -modfile=tools/go.mod misspell -error -locale=US -w **.md

vulncheck:
	go tool -modfile=tools/go.mod govulncheck ./...

build:
	go tool -modfile=tools/go.mod goreleaser build --clean --single-target --snapshot

