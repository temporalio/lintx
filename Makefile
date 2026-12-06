ONELINT ?= onelint

.PHONY: test validate

test:
	go test -race -shuffle=on ./...
	cd tests && go test -race -shuffle=on ./...

validate:
	@command -v "$(ONELINT)" >/dev/null || { echo "Cannot find $(ONELINT). Put a development build of onelint on PATH or set ONELINT to its path." >&2; exit 1; }
	"$(ONELINT)" --config .onelint.validation.yaml config
