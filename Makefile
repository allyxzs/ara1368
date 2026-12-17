.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1368-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1368 demo
grafico:
	./bin/ara1368 grafico assets/grafico.svg
serve:
	./bin/ara1368 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1368 grafico /tmp/ara1368-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1368-grafico-check.svg
	./bin/ara1368 demo > /dev/null
	./bin/ara1368 explore exemplo/festas.json > /dev/null
clean:
	rm -f bin/.ara1368-bin
