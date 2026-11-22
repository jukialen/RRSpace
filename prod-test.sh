#!/usr/bin/env bash
set -e

# Sprzątanie przy Ctrl+C
cleanup() {
    echo ""
    echo "Zatrzymywanie kontenera produkcyjnego..."
    podman stop rrspace_backend_prod 2>/dev/null || true
    exit 0
}
trap cleanup SIGINT SIGTERM

if [ ! -f "backend/go.sum" ]; then
    echo "Tworzenie backend/go.sum..."
    podman run --rm -v ./backend:/app -w /app golang:1.26-bookworm go mod tidy
fi

echo "Budowanie obrazu produkcyjnego..."
podman build --target prod -t rrspace-backend:latest ./backend

echo "Czyszczenie poprzedniego kontenera testowego (jeśli istnieje)..."
podman rm -f rrspace_backend_prod 2>/dev/null || true

echo "Uruchamianie kontenera backendu w trybie prod..."
# Eksportujemy BC_PORT z .env (lub domyślnie 8080)
BC_PORT=${BC_PORT:-8080}
podman run -d --rm --name rrspace_backend_prod \
  --env-file .env \
  -p "${BC_PORT}:${BC_PORT}" \
  rrspace-backend:latest

echo "Backend działa pod adresem: http://localhost:${BC_PORT}"