#!/usr/bin/env just --justfile

run:
    go run ./app

blackbox-test:
    go test -v -count=1 -tags blackbox ./app

update:
    go get -u
    go mod tidy -v

check:
    go test ./app
    golangci-lint run --build-tags blackbox

lint:
    go fmt ./app
    golangci-lint run --build-tags blackbox

test-codecrafters:
    codecrafters test

test-all-codecrafters:
    codecrafters test -previous

submit-codecrafters:
    codecrafters submit
