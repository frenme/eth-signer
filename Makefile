.PHONY: build clean run keygen balance all

BINARY_NAME=ethereum-signer
KEYGEN_BINARY=keygen
BALANCE_BINARY=balance
CMD_PATH=./cmd/ethereum-signer
KEYGEN_PATH=./cmd/keygen
BALANCE_PATH=./cmd/balance

build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

keygen:
	go build -o $(KEYGEN_BINARY) $(KEYGEN_PATH)

balance:
	go build -o $(BALANCE_BINARY) $(BALANCE_PATH)

all: build keygen balance

clean:
	rm -f $(BINARY_NAME) $(KEYGEN_BINARY) $(BALANCE_BINARY)

run: build
	./$(BINARY_NAME)

deps:
	go mod tidy
	go mod download