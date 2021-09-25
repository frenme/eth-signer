.PHONY: build clean run

BINARY_NAME=ethereum-signer
CMD_PATH=./cmd/ethereum-signer

build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

clean:
	rm -f $(BINARY_NAME)

run: build
	./$(BINARY_NAME)

deps:
	go mod tidy
	go mod download