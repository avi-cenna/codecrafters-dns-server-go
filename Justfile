#!/usr/bin/env just --justfile

run:
    go run ./app

blackbox-test:
    go test -v -count=1 ./app

update:
    go get -u
    go mod tidy -v

check:
    go test ./app
    golangci-lint run

lint:
    go fmt ./app
    golangci-lint run

test-codecrafters:
    codecrafters test

test-all-codecrafters:
    codecrafters test -previous

submit-codecrafters:
    codecrafters submit
