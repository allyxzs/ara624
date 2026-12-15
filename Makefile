.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara624-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara624 demo

grafico:
	./bin/ara624 grafico assets/grafico.svg

serve:
	./bin/ara624 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara624 grafico /tmp/ara624-grafico-check.svg
	diff assets/grafico.svg /tmp/ara624-grafico-check.svg
	./bin/ara624 demo > /dev/null

clean:
	rm -f bin/.ara624-bin
