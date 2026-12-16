.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara992-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara992 demo

grafico:
	./bin/ara992 grafico assets/grafico.svg

serve:
	./bin/ara992 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara992 grafico /tmp/ara992-grafico-check.svg
	diff assets/grafico.svg /tmp/ara992-grafico-check.svg
	./bin/ara992 demo > /dev/null
	./bin/ara992 analisar exemplo/sinais.json > /dev/null

clean:
	rm -f bin/.ara992-bin
