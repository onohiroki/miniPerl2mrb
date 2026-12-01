GO ?= go
PERL ?= perl
MINIPERL ?= ./bin/miniperl

.PHONY: all test go-test corpus golden test-miniperl list fmt vet build check clean

all: test

test: go-test corpus

go-test:
	$(GO) test ./...

corpus:
	$(GO) run ./cmd/perlcompat

golden:
	$(GO) run ./cmd/perlcompat -update

test-miniperl:
	$(GO) run ./cmd/perlcompat -miniperl $(MINIPERL)

list:
	$(GO) run ./cmd/perlcompat -list

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

build:
	$(GO) build ./...

check: fmt vet test

clean:
	rm -rf bin
