.PHONY: build clean run keygen balance decode all test

BINARY_NAME=ethereum-signer
KEYGEN_BINARY=keygen
BALANCE_BINARY=balance
DECODE_BINARY=decode
CMD_PATH=./cmd/ethereum-signer
KEYGEN_PATH=./cmd/keygen
BALANCE_PATH=./cmd/balance
DECODE_PATH=./cmd/decode

build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

keygen:
	go build -o $(KEYGEN_BINARY) $(KEYGEN_PATH)

balance:
	go build -o $(BALANCE_BINARY) $(BALANCE_PATH)

decode:
	go build -o $(DECODE_BINARY) $(DECODE_PATH)

all: build keygen balance decode

test:
	go test ./...

clean:
	rm -f $(BINARY_NAME) $(KEYGEN_BINARY) $(BALANCE_BINARY) $(DECODE_BINARY)

run: build
	./$(BINARY_NAME)

deps:
	go mod tidy
	go mod download