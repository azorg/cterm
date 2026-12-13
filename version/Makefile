# Make file for go package
# Last changes:
#  - 2026.03.13: add test cover

.PHONY: all fmt simplify vet test clean doc readme readme-check

all: fmt simplify vet test doc

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet

test:
	go test -coverprofile=test-cover.out -v
	go tool cover -html=test-cover.out -o test-cover.html
	go tool cover -func=test-cover.out | grep total
	@rm -f test-cover.out

clean:
	rm -f README.txt
	rm -f README.md
	rm -f test-cover.out
	rm -f test-cover.html

# README пакета из go doc (REGULATION §2.8, ai-rnd D-20):
# README.md — ai-rnd/tools/godocmd, README.txt — go doc -all.
AI_RND  ?= $(HOME)/work/ai-rnd
GODOCMD ?= $(AI_RND)/bin/godocmd

doc: readme

readme:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@"$(GODOCMD)" -o README.md
	@go doc -all . > README.txt

readme-check:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@"$(GODOCMD)" -o README.md -check
	@go doc -all . | cmp -s - README.txt || { echo "README.txt устарел (make readme)"; exit 1; }

