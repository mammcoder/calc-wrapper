APP_NAME := calc-wrapper.exe
GOOS ?= windows
GOARCH ?= amd64

.PHONY: build
build:
	@GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "-H=windowsgui" -o $(APP_NAME) .

.PHONY: clean
clean:
	@rm -f $(APP_NAME)
