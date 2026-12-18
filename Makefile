.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1808-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1808 demo
grafico:
	./bin/ara1808 grafico assets/grafico.svg
serve:
	./bin/ara1808 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1808 grafico /tmp/ara1808-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1808-grafico-check.svg
	./bin/ara1808 demo > /dev/null
	./bin/ara1808 plan exemplo/ev-trip.json > /dev/null
clean:
	rm -f bin/.ara1808-bin
