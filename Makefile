# 编译
.DEFAULT_GOAL := build
.PHONY: build test clean run-backtest run-live

build:
	go build -o bin/backtest ./cmd/backtest/
	go build -o bin/live ./cmd/live/
	go build -o bin/data ./cmd/data/

test:
	go test ./...

run-backtest: build
	./bin/backtest

run-live: build
	./bin/live

python-deps:
	pip install akshare pandas

clean:
	rm -rf bin/
	go clean

fmt:
	go fmt ./...
