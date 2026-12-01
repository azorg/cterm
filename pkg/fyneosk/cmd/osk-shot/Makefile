# Make file for go package osk-shot
# Last changes:
#  - 2026.11.27: создан (скриншот экранной клавиатуры)

export GODEBUG = asyncpreemptoff=1
GOMARKDOC ?= $(HOME)/go/bin/gomarkdoc

# Пакет собирается только с тегом gui: он тянет fyne/app (cgo/OpenGL).
TAGS = gui

.PHONY: all fmt simplify vet test doc clean

all: fmt simplify vet test doc

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet -tags $(TAGS) ./...

test:
	go test -tags $(TAGS) -race -cover -coverprofile=test-cover.out -covermode=atomic
	@go tool cover -html=test-cover.out -o test-cover.html
	@rm -f test-cover.out

# README.txt и README.md собираются из go doc (doc.go и комментариев).
doc: README.txt README.md

README.txt: *.go
	GOFLAGS=-tags=$(TAGS) go doc -all > README.txt

README.md: *.go $(GOMARKDOC)
	GOFLAGS=-tags=$(TAGS) CGO_ENABLED=0 $(GOMARKDOC) -o README.md

$(GOMARKDOC):
	go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest

clean:
	rm -f README.txt README.md test-cover.out test-cover.html
