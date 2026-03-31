all: build

build:
	go build -o oddauth ./cmd/oddauth
	go build -o oddauth-passwd ./cmd/oddauth-passwd

clean:
	rm -f oddauth oddauth-passwd

run:
	go run ./cmd/oddauth

fmt:
	go fmt ./...

test:
	go test ./...
