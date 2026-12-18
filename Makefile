.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1940-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1940 demo
grafico:
	./bin/ara1940 grafico assets/grafico.svg
serve:
	./bin/ara1940 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1940 grafico /tmp/ara1940-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1940-grafico-check.svg
	./bin/ara1940 demo > /dev/null
	./bin/ara1940 market exemplo/market.json > /dev/null
clean:
	rm -f bin/.ara1940-bin
