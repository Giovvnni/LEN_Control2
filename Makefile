.PHONY: all build run clean

all: run

build:
	go build -o ejecutor ./cmd/ejecutor

run: build
	./ejecutor -n 3000 -umbral_media 20.25 -archivo resultados.csv -dificultad 6 -primos 5000000 -repeticiones 30
	go run ./cmd/analisis/main.go resultados.csv

clean:
	-rm -f ejecutor resultados*.csv
