#!/bin/bash
cd "$(dirname "$0")/backend"
echo "=== Running go mod tidy in: $(pwd) ==="
go mod tidy
echo ""
echo "=== Result: exit code $? ==="
echo ""
echo "Press any key to close..."
read -n 1
