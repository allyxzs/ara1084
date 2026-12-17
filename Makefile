.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1084-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1084 demo
grafico:
	./bin/ara1084 grafico assets/grafico.svg
serve:
	./bin/ara1084 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1084 grafico /tmp/ara1084-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1084-grafico-check.svg
	./bin/ara1084 demo > /dev/null
	./bin/ara1084 simulate exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1084-bin
