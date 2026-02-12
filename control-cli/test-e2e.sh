#!/bin/sh
set -e

# Default to localhost if not set
BASE_URL=${BASE_URL:-"http://localhost:8080"}

echo "Building controlctl..."
go build -o controlctl .

echo "Running E2E tests against $BASE_URL"

# 1. Health Check
echo "1. Checking Health..."
./controlctl --base-url "$BASE_URL" health

# 2. Apply Resource
echo "2. Applying Resource..."
echo '{"name": "test-resource", "spec": {"replicas": 3}}' > resource.json
./controlctl --base-url "$BASE_URL" apply widget --file resource.json

# 3. Get Resource
echo "3. Getting Resource..."
OUTPUT=$(./controlctl --base-url "$BASE_URL" get widget test-resource)
echo "$OUTPUT"
if echo "$OUTPUT" | grep -q "test-resource"; then
    echo "PASS: Resource found"
else
    echo "FAIL: Resource not found"
    exit 1
fi

# 4. List Resources
echo "4. Listing Resources..."
OUTPUT=$(./controlctl --base-url "$BASE_URL" get widget)
echo "$OUTPUT"
if echo "$OUTPUT" | grep -q "test-resource"; then
    echo "PASS: Resource found in list"
else
    echo "FAIL: Resource not found in list"
    exit 1
fi

# 5. Delete Resource
echo "5. Deleting Resource..."
./controlctl --base-url "$BASE_URL" delete widget test-resource

# 6. Verify Deletion
echo "6. Verifying Deletion..."
set +e
./controlctl --base-url "$BASE_URL" get widget test-resource > /dev/null 2>&1
EXIT_CODE=$?
set -e

if [ $EXIT_CODE -ne 0 ]; then
     echo "PASS: Resource lookup failed as expected"
else
     echo "FAIL: Resource lookup succeeded unexpectedly"
     exit 1
fi

# Cleanup
rm -f resource.json controlctl

echo "All E2E tests passed!"
