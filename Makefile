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
	for name in server client root-client nobody-client; do \
		profile=$$name; \
		cn=; \
		case "$$name" in \
			root-client|nobody-client) profile=client; cn=$${name%-client} ;; \
		esac; \
		cfssl gencert \
			-ca="$$work/ca.pem" \
			-ca-key="$$work/ca-key.pem" \
			-config=configs/cfssl/ca-config.json \
			-profile="$$profile" \
			-cn="$$cn" \
			"configs/cfssl/$$profile-csr.json" > "$$work/result.json"; \
		cfssljson -bare "$$work/$$name" < "$$work/result.json"; \
	done; \
	mv "$$work/ca.pem" "$$work/ca-key.pem" "$$work/ca.csr" \
		"$$work/server.pem" "$$work/server-key.pem" "$$work/server.csr" \
		"$$work/client.pem" "$$work/client-key.pem" "$$work/client.csr" \
		"$$work/root-client.pem" "$$work/root-client-key.pem" "$$work/root-client.csr" \
		"$$work/nobody-client.pem" "$$work/nobody-client-key.pem" "$$work/nobody-client.csr" \
		"$(CONFIG_PATH)/"

.PHONY: test_race
test_race:
	go test -race ./...

.PHONY: test_debug
test_debug:
	go test -v ./internal/adapters/grpc -args -debug=true

.PHONY: compile
compile:
	./bin/buf generate

run:
	go run ./cmd/server

