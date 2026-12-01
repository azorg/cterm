# Make file for go package
# Last changes:
#  - 2026.03.13-15: add test cover
#  - 2026.04.24: add GODEBUG export
#  - 2026.11.16: test-race + atomic coverage (unified package Makefile)

export GODEBUG = asyncpreemptoff=1

.PHONY: all fmt simplify vet test clean doc

all: fmt simplify vet test doc

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet

test:
	go test -race -cover -v -coverprofile=test-cover.out -covermode=atomic #./...
	@#go test	-bench=. -benchmem ./...
	@go tool cover -html=test-cover.out -o test-cover.html
	@#go tool cover -func=test-cover.out | grep total
	@rm -f test-cover.out

clean:
	rm -f README.txt
	rm -f README.md
	rm -f test-cover.out
	rm -f test-cover.html

doc: README.txt README.md

README.txt: *.go
	go doc -all > README.txt

README.md: *.go ~/go/bin/gomarkdoc
	~/go/bin/gomarkdoc -o README.md

~/go/bin/gomarkdoc:
	go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest
