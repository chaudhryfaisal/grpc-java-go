# gRPC Crypto Service - HTTP vs Unix Socket Performance Comparison

A high-performance gRPC service implementation with Java server and Go client, designed to benchmark the performance differences between HTTP/2 and Unix domain socket transports.

## 🏗️ Architecture

```
grpc-java-go/
├── proto/                    # Protocol Buffer definitions
│   └── crypto.proto         # Service and message definitions
├── java-server/             # High-performance Java gRPC server
│   ├── src/main/java/
│   │   └── com/crypto/
│   │       ├── CryptoServer.java        # Dual-transport server
│   │       └── CryptoServiceImpl.java   # Mock crypto operations
│   └── pom.xml              # Maven dependencies
├── go-client/               # Go gRPC client and benchmarks
│   ├── client/
│   │   └── crypto_client.go # Client with HTTP/Unix support
│   ├── benchmark/
│   │   └── benchmark_test.go # Performance benchmarks
│   ├── test/
│   │   └── simple_test.go   # End-to-end tests
│   └── proto/               # Generated Go protobuf files
├── Makefile                 # Build automation and commands
└── config.yaml             # Configuration file
```

## 🚀 Features

### Java Server (Maximum Performance)
- **Dual Transport Support**: HTTP/2 (port 9090) and Unix domain socket (`/tmp/crypto.sock`)
- **Netty Optimization**: Uses Epoll event loops for Linux performance
- **Mock Crypto Operations**: Immediate responses with dummy data for pure transport benchmarking
- **Precise Timing**: Nanosecond-precision elapsed time measurement
- **Memory Efficient**: Pre-allocated byte arrays and minimal object allocation

### Go Client & Benchmarks
- **Dual Transport Support**: Seamless switching between HTTP and Unix socket connections
- **Connection Pooling**: Optimized connection management with keepalive
- **Comprehensive Benchmarks**: Statistical analysis with percentile measurements
- **Performance Comparison**: Automated HTTP vs Unix socket performance analysis

### Supported Crypto Operations
- `PING` - Connectivity test
- `ECC_SIGN` - ECC signature (64-byte response)
- `RSA_SIGN` - RSA signature (256-byte response)
- `RSA_ENCRYPT/DECRYPT` - RSA encryption with padding simulation
- `AES_ENCRYPT/DECRYPT_CBC` - AES CBC with IV
- `AES_ENCRYPT/DECRYPT_GCM` - AES GCM with authentication tag

## 📋 Prerequisites

- **Java 11+** with Maven
- **Go 1.21+**
- **Protocol Buffers compiler** (`protoc`)
- **Linux** (for optimal Unix socket and Epoll performance)

## 🛠️ Quick Start

### 1. Install Dependencies

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install -y openjdk-11-jdk maven golang-go protobuf-compiler

# Install Go protobuf plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 2. Build Everything

```bash
make all
```

### 3. Start the Server

```bash
make server
```

The server will start on:
- HTTP/2: `localhost:9090`
- Unix socket: `/tmp/crypto.sock`

### 4. Run Tests (in a new terminal)

```bash
make test
```

### 5. Run Benchmarks

```bash
make benchmark
```

### Available Make Targets

```bash
make help          # Show all available commands
make proto         # Generate protobuf files
make build-java    # Build Java server only
make build-go      # Build Go client only
make build         # Build both Java and Go
make test          # Run end-to-end tests
make benchmark     # Run performance benchmarks
make server        # Start server (foreground)
make clean         # Clean build artifacts
```

## 📊 Benchmark Results

The benchmark suite provides comprehensive performance analysis:

### Metrics Measured
- **Latency**: Average, Min, Max, P50, P95, P99
- **Throughput**: Requests per second
- **Performance Improvement**: Unix vs HTTP percentage gains

### Sample Output
```
=== gRPC Performance Benchmark Results ===

Transport  Operation       DataSize Iters  AvgLatency   MinLatency   MaxLatency   P50          P95          P99          RPS
HTTP       PING            64       1000   245.2µs      89.1µs       2.1ms        198.3µs      456.7µs      891.2µs      4081.6
Unix       PING            64       1000   156.8µs      67.2µs       1.3ms        142.1µs      298.4µs      567.9µs      6377.6
HTTP       ECC_SIGN        64       1000   267.4µs      95.3µs       2.3ms        221.7µs      489.2µs      923.1µs      3740.8
Unix       ECC_SIGN        64       1000   171.2µs      72.1µs       1.4ms        156.8µs      321.5µs      598.7µs      5841.2

=== Performance Comparison Summary ===

PING_64:
  Latency improvement (Unix vs HTTP): 36.1%
  Throughput improvement (Unix vs HTTP): 56.3%

ECC_SIGN_64:
  Latency improvement (Unix vs HTTP): 36.0%
  Throughput improvement (Unix vs HTTP): 56.2%
```

## 🔧 Manual Usage

### Java Server

```bash
# Start server (foreground)
make server

# Start server in background
make server &

# Stop background server
make stop-server

# Or start manually with custom JVM options
cd java-server
java -Xmx2g -XX:+UseG1GC -cp target/classes:target/dependency/* com.crypto.CryptoServer
```

### Go Client Examples

```go
package main

import (
    "context"
    "fmt"
    "time"
    
    "github.com/crypto/client/client"
)

func main() {
    // HTTP client
    httpConfig := client.ConnectionConfig{
        Address: "localhost",
        Port:    9090,
        Timeout: 30 * time.Second,
    }
    httpClient, _ := client.NewHTTPClient(httpConfig)
    defer httpClient.Close()
    
    // Unix socket client
    unixConfig := client.ConnectionConfig{
        SocketPath: "/tmp/crypto.sock",
        Timeout:    30 * time.Second,
    }
    unixClient, _ := client.NewUnixClient(unixConfig)
    defer unixClient.Close()
    
    // Test connectivity
    ctx := context.Background()
    resp, _ := httpClient.Ping(ctx)
    fmt.Printf("HTTP Ping: %d ns\n", resp.Elapsed)
    
    resp, _ = unixClient.Ping(ctx)
    fmt.Printf("Unix Ping: %d ns\n", resp.Elapsed)
}
```

### Custom Benchmarks

```bash
# Quick ping comparison
make benchmark

# Or run specific benchmarks manually
cd go-client
go test -bench="BenchmarkPing" ./benchmark

# Full HTTP vs Unix comparison
go test -bench="BenchmarkHTTPvUnix" -timeout=10m ./benchmark

# Custom benchmark duration
go test -bench="BenchmarkPingHTTP" -benchtime=10s ./benchmark
```

## ⚡ Performance Optimizations

### Java Server Optimizations
- **Epoll Event Loops**: Linux-optimized I/O for maximum performance
- **Direct Executor**: Eliminates thread context switching overhead
- **Pre-allocated Buffers**: Reduces garbage collection pressure
- **Optimized Thread Pools**: CPU core-based worker thread sizing

### Go Client Optimizations
- **Connection Pooling**: Reuses connections for multiple requests
- **Keepalive Configuration**: Maintains persistent connections
- **Message Size Limits**: Optimized for large payloads
- **Context Timeouts**: Prevents hanging requests

## 🔍 Expected Performance Characteristics

### Unix Domain Sockets vs HTTP/2
- **Lower Latency**: 30-40% improvement typical
- **Higher Throughput**: 50-60% improvement typical
- **Lower CPU Usage**: Bypasses network stack
- **Better Scalability**: More efficient for same-machine communication

### Use Cases
- **Unix Sockets**: Microservices on same host, sidecar patterns
- **HTTP/2**: Cross-network communication, load balancing, service mesh

## 🐛 Troubleshooting

### Common Issues

1. **Server won't start**
   ```bash
   # Clean and rebuild
   make clean
   make build-java
   
   # Check if ports are available
   netstat -ln | grep 9090
   lsof /tmp/crypto.sock
   ```

2. **Permission denied on Unix socket**
   ```bash
   # Clean socket and restart
   make stop-server
   make server
   ```

3. **Benchmark connection failures**
   ```bash
   # Verify server is running
   nc -z localhost 9090
   # Check Unix socket
   nc -U /tmp/crypto.sock
   
   # Restart server if needed
   make stop-server
   make server &
   ```

4. **Build errors**
   ```bash
   # Clean and rebuild everything
   make clean
   make all
   ```

## 📈 Extending the Benchmark

### Adding New Operations
1. Update `proto/crypto.proto` with new operation enum
2. Regenerate protobuf: `make proto`
3. Implement operation in `CryptoServiceImpl.java`
4. Add client method in `crypto_client.go`
5. Include in benchmark suite
6. Rebuild: `make build`

### Custom Data Sizes
Modify `benchmark_test.go`:
```go
dataSizes := []int{128, 512, 2048, 8192} // Custom sizes
```

### Different Key Sizes
Update RSA/AES key sizes in benchmark configuration.

### Development Workflow
```bash
# Quick development cycle
make dev          # Clean, build, test, and stop

# Manual development
make clean        # Clean everything
make all          # Build everything
make server &     # Start server in background
make test         # Run tests
make benchmark    # Run benchmarks
make stop-server  # Stop server
```

## 📝 License

This project is provided as-is for performance testing and educational purposes.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

---

**Performance Note**: Results may vary based on hardware, OS configuration, and system load. Run benchmarks multiple times for consistent measurements.