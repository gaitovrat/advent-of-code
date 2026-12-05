YEAR ?= 2026
DAY  ?= 01

PKG   := ./$(YEAR)/$(DAY)
INPUT := inputs/$(YEAR)/$(DAY)/input.txt
BIN   := bin/$(YEAR)-$(DAY)

.PHONY: run build test clean
run: build
	./$(BIN) -input $(INPUT)

build:
	go build -o $(BIN) $(PKG)

test:
	go test -v $(PKG)

clean:
	rm -rf bin
