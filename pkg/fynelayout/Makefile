# Make file for go package fynelayout
# Last changes:
#  - 2026.11.26: создан (общие действия/умолчания/политика вкладок и плиток)

export GODEBUG = asyncpreemptoff=1
GOMARKDOC ?= $(HOME)/go/bin/gomarkdoc

.PHONY: all fmt simplify vet test doc clean

all: fmt simplify vet test doc

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet ./...

test:
	go test -race -cover -coverprofile=test-cover.out -covermode=atomic
	@go tool cover -html=test-cover.out -o test-cover.html
	@rm -f test-cover.out

# README.txt и README.md собираются из go doc (doc.go и комментариев).
doc: README.txt README.md

README.txt: *.go
	go doc -all > README.txt

README.md: *.go $(GOMARKDOC)
	GOFLAGS= CGO_ENABLED=0 $(GOMARKDOC) -o README.md

$(GOMARKDOC):
	go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest

clean:
	rm -f README.txt README.md test-cover.out test-cover.html
