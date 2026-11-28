EXEC = gogrep
PATTERN = pattern
PATH = test_rep

lint:
	@go vet ./...
	@gofmt -w .
	@gofmt -l .

run: lint
	@go run ./gogrep $(PATTERN) $(PATH)

build: lint
	@go build -o $(EXEC) .

test:
	go test -v -race ./...

clean:
	rm $(EXEC)