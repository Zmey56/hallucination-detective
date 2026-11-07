.PHONY: test vet fmt play serve docker
test:   ; go test -race -count=1 ./...
vet:    ; go vet ./...
fmt:    ; gofmt -l -w .
play:   ; go run ./cmd/play
serve:  ; go run ./cmd/server
docker: ; docker build -t hallucination-detective .
