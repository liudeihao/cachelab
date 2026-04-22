# 在仓库根目录执行。Windows 建议用 Git Bash 的 make；无 make 时见 README「批量实验」。

GO ?= go
ifeq ($(OS),Windows_NT)
BIN := bin/cachelab.exe
else
BIN := bin/cachelab
endif

.PHONY: test build experiments expbatch

test:
	$(GO) test ./...

build:
	$(GO) build -o $(BIN) ./cmd/cachelab

# 先编译再批量跑 experiments/default.json，结果在 results/
experiments: build expbatch

expbatch:
	$(GO) run ./cmd/expbatch -bin $(BIN) -config experiments/default.json -out results
