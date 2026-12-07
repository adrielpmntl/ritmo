subir:
	docker compose up --build -d

parar:
	docker compose down

testes:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src golang:1.27-alpine go test ./...

.PHONY: subir parar testes
