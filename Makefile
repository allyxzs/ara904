.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara904-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara904 demo

grafico:
	./bin/ara904 grafico assets/grafico.svg

serve:
	./bin/ara904 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara904 grafico /tmp/ara904-grafico-check.svg
	diff assets/grafico.svg /tmp/ara904-grafico-check.svg
	./bin/ara904 demo > /dev/null

clean:
	rm -f bin/.ara904-bin
