COVER_PKGS := ./handlers/...,./videos/...,./routes/...
MIN_COVERAGE := 80

.PHONY: coverage-html test coverage build docker

test:
	go test ./...

coverage:
	go test -coverpkg=$(COVER_PKGS) -coverprofile=coverage.out ./tests/...
	@go tool cover -func=coverage.out | awk '/^total:/ { sub("%","",$$3); print "coverage: " $$3 "%"; if ($$3 + 0 < $(MIN_COVERAGE)) { print "coverage below $(MIN_COVERAGE)%"; exit 1 } }'

build:
	npm run build
	go build -o app .

docker:
	docker build -t fiapx/web:local .

coverage-html: coverage
	go tool cover -html=coverage.out -o coverage.html
