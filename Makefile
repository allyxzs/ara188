# ARA 188 — Clima & Tempo (Go, só stdlib)
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara188-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara188 demo

grafico:
	./bin/ara188 grafico assets/grafico.svg

serve:
	./bin/ara188 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara188 grafico /tmp/ara188-grafico-check.svg
	diff assets/grafico.svg /tmp/ara188-grafico-check.svg
	./bin/ara188 demo > /dev/null
	./bin/ara188 analisar exemplo/clima.json > /dev/null
	./bin/ara188 fenomeno "frente fria" > /dev/null

clean:
	rm -f bin/.ara188-bin
