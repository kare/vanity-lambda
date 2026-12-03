.PHONY: build
build:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bootstrap .

.PHONY: package
package: build
	zip function.zip bootstrap

.PHONY: clean
clean:
	$(RM) function.zip bootstrap

