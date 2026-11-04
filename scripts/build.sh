#!/usr/bin/env bash
set -euo pipefail

OUTPUT_DIR="dist"
mkdir -p "$OUTPUT_DIR"

echo "======================================================"
echo "  Compilando Analizador SIAF Formato A"
echo "======================================================"

echo "==> 1. Ejecutando pruebas unitarias..."
go test ./...

echo "==> 2. Compilando binario para Linux (pruebas locales)..."
go build -ldflags="-s -w" -o "${OUTPUT_DIR}/siaf_analizador_linux" cmd/app/main.go

echo "==> 3. Compilación cruzada para Windows (64-bit portable)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/siaf_analizador.exe" cmd/app/main.go

echo ""
echo "==> ¡Proceso finalizado con éxito!"
echo "Archivos generados en ${OUTPUT_DIR}/:"
ls -lh "$OUTPUT_DIR"
