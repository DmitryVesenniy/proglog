CONFIG_PATH = $(if $(CONFIG_DIR),$(CONFIG_DIR),$(HOME)/.proglog)

.PHONY: init
init:
	umask 077 && mkdir -p "$(CONFIG_PATH)"

.PHONY: gencert
gencert: export PATH := $(CURDIR)/bin:$(PATH)
gencert: init
	@set -eu; \
	umask 077; \
	work=$$(mktemp -d "$(CONFIG_PATH)/.gencert.XXXXXX"); \
	trap 'rm -rf -- "$$work"' EXIT; \
	trap 'exit 1' HUP INT TERM; \
	cfssl gencert -initca configs/cfssl/ca-csr.json > "$$work/result.json"; \
	cfssljson -bare "$$work/ca" < "$$work/result.json"; \
	for profile in server client; do \
		cfssl gencert \
			-ca="$$work/ca.pem" \
			-ca-key="$$work/ca-key.pem" \
			-config=configs/cfssl/ca-config.json \
			-profile="$$profile" \
			"configs/cfssl/$$profile-csr.json" > "$$work/result.json"; \
		cfssljson -bare "$$work/$$profile" < "$$work/result.json"; \
	done; \
	mv "$$work/ca.pem" "$$work/ca-key.pem" "$$work/ca.csr" \
		"$$work/server.pem" "$$work/server-key.pem" "$$work/server.csr" \
		"$$work/client.pem" "$$work/client-key.pem" "$$work/client.csr" \
		"$(CONFIG_PATH)/"

.PHONY: test
test:
	go test -race ./...

.PHONY: compile
compile:
	./bin/buf generate

run:
	go run ./cmd/server

