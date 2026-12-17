.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1272-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1272 demo
grafico:
	./bin/ara1272 grafico assets/grafico.svg
serve:
	./bin/ara1272 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1272 grafico /tmp/ara1272-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1272-grafico-check.svg
	./bin/ara1272 demo > /dev/null
	./bin/ara1272 panel exemplo/roles.json > /dev/null
clean:
	rm -f bin/.ara1272-bin
