.PHONY: test

test:
	go test -race -shuffle=on ./...
