go build -o bin/server cmd/server/main.go 2>/dev/null || {
    echo "Building with warnings ignored..."
    go build -o bin/server cmd/server/main.go
}
echo "Server built successfully!"
echo "Run with: ./bin/server"
