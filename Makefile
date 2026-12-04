run:
	@go mod tidy && \
	go run ./cmd/qports

build:
	@go mod tidy && \
	go build -o bin/qports ./cmd/qports && \
	./bin/qports

clean-bin:
	@rm -rf ./bin/
