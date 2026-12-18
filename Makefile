.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2052-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2052 demo
grafico:
	./bin/ara2052 grafico assets/grafico.svg
serve:
	./bin/ara2052 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2052 grafico /tmp/ara2052-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2052-grafico-check.svg
	./bin/ara2052 demo > /dev/null
	./bin/ara2052 assess exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2052-bin
