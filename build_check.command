#!/bin/bash
cd "$(dirname "$0")/backend"
echo "=== Building backend in: $(pwd) ==="
echo ""
go build ./... 2>&1
EXIT=$?
echo ""
if [ $EXIT -eq 0 ]; then
  echo "BUILD SUCCEEDED — zero errors"
else
  echo "BUILD FAILED — exit code $EXIT"
fi
echo ""
echo "Press any key to close..."
read -n 1
