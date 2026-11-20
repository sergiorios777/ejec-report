#!/usr/bin/env bash
set -euo pipefail

# Asegurar ejecución desde la raíz del proyecto sin importar desde dónde se invoque el script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$ROOT_DIR"

OUTPUT_DIR="dist"
mkdir -p "$OUTPUT_DIR"

echo "======================================================"
echo "  Compilando Analizador SIAF Formato A"
echo "======================================================"

echo "==> 1. Ejecutando pruebas unitarias..."
go test ./...

echo "==> 2. Compilación cruzada para Linux (64-bit)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/siaf_analizador_linux" ./cmd/app

echo "==> 3. Compilación cruzada para Windows (64-bit portable)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/siaf_analizador.exe" ./cmd/app

echo ""
echo "==> ¡Proceso finalizado con éxito!"
echo "Archivos generados en ${OUTPUT_DIR}/:"
ls -lh "$OUTPUT_DIR"
