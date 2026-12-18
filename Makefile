.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1724-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1724 demo
grafico:
	./bin/ara1724 grafico assets/grafico.svg
serve:
	./bin/ara1724 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1724 grafico /tmp/ara1724-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1724-grafico-check.svg
	./bin/ara1724 demo > /dev/null
	./bin/ara1724 analyze exemplo/saques.json > /dev/null
clean:
	rm -f bin/.ara1724-bin
