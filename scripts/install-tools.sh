#!/usr/bin/env bash
set -euo pipefail

echo "Installing golangci-lint..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.62.2

echo "Installing air (Go hot reload)..."
go install github.com/air-verse/air@latest

echo "Done. Make sure $(go env GOPATH)/bin is in your PATH."
