.PHONY: test

test:
	go clean -cache
	go test -race -count=1000 ./...

