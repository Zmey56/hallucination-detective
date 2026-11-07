.PHONY: test vet fmt play serve docker integration fuzz golden
test:        ; go test -race -count=1 ./...
vet:         ; go vet ./...
fmt:         ; gofmt -l -w .
play:        ; go run ./cmd/play
serve:       ; go run ./cmd/server
docker:      ; docker build -t hallucination-detective .
integration: ; go test -race -count=1 -tags=integration ./cmd/server
fuzz:        ; go test -run='^$$' -fuzz='^FuzzLoad$$' -fuzztime=20s ./detective && go test -run='^$$' -fuzz='^FuzzVerdictBody$$' -fuzztime=20s ./internal/server
golden:      ; go test ./cmd/play -update
