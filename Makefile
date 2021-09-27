.PHONY: build clean run keygen

BINARY_NAME=ethereum-signer
KEYGEN_BINARY=keygen
CMD_PATH=./cmd/ethereum-signer
KEYGEN_PATH=./cmd/keygen

build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

keygen:
	go build -o $(KEYGEN_BINARY) $(KEYGEN_PATH)

clean:
	rm -f $(BINARY_NAME) $(KEYGEN_BINARY)

run: build
	./$(BINARY_NAME)

deps:
	go mod tidy
	go mod download