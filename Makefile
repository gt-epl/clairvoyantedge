.PHONY: all clean clientrunner cloud edge

BIN_DIR := bin
GOOS := linux
GOARCH := amd64

all: clientrunner cloud edge

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

clientrunner: $(BIN_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BIN_DIR)/clientrunner ./cmd/clientrunner

cloud: $(BIN_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BIN_DIR)/cloud ./cmd/cloud

edge: $(BIN_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BIN_DIR)/edge ./cmd/edge

clean:
	rm -rf $(BIN_DIR)
