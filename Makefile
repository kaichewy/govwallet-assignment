.PHONY: build test clean docker-build

build:
	go build -o govwallet ./cmd/cli

test:
	go test ./... -v

clean:
	rm -f govwallet
	rm -f data/redemptions.json

docker-build:
	docker build -t govwallet .
