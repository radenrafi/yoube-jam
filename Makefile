BIN := bin/youbejam

.PHONY: build web server run dev test clean

build: web server

web:
	cd web && npm install --no-audit --no-fund && npm run build

server:
	cd server && go build -o ../$(BIN) ./cmd/youbejam

run: build
	./$(BIN)

# Backend on :8080 + Vite dev server with hot reload on :5173
dev:
	@echo "Jalankan di dua terminal:"
	@echo "  cd server && go run ./cmd/youbejam"
	@echo "  cd web && npm run dev"

test:
	cd server && go test ./...
	cd web && npm run typecheck

clean:
	rm -rf bin web/node_modules
