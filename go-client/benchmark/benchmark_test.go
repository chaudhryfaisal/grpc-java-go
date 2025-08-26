package benchmark

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"sort"
	"testing"
	"time"

	"github.com/crypto/client/client"
	pb "github.com/crypto/client/proto"
)

const (
	httpAddress    = "localhost"
	httpPort       = 9090
	unixSocketPath = "/tmp/crypto.sock"
	
	// Test data sizes
	smallDataSize  = 64    // 64 bytes
	mediumDataSize = 1024  // 1KB
	largeDataSize  = 65536 // 64KB
)

// BenchmarkResult holds performance metrics
type BenchmarkResult struct {
	Transport    string
	Operation    string
	DataSize     int
	Iterations   int
	TotalTime    time.Duration
	AvgLatency   time.Duration
	MinLatency   time.Duration
	MaxLatency   time.Duration
	P50Latency   time.Duration
	P95Latency   time.Duration
	P99Latency   time.Duration
	Throughput   float64 // requests per second
}

// generateTestData creates random test data of specified size
func generateTestData(size int) []byte {
	data := make([]byte, size)
	rand.Read(data)
	return data
}

// measureLatencies performs multiple operations and measures latencies
func measureLatencies(client *client.CryptoClient, operation pb.RpcOperation, data []byte, iterations int) ([]time.Duration, error) {
	latencies := make([]time.Duration, iterations)
	
	for i := 0; i < iterations; i++ {
		start := time.Now()
		
		req := &pb.RpcRequest{
			Operation: operation,
			KeySize:   2048, // Default RSA key size
			Data:      data,
			Data_2:    nil,
		}
		
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		_, err := client.Process(ctx, req)
		cancel()
		
		if err != nil {
			return nil, fmt.Errorf("operation failed: %v", err)
		}
		
		latencies[i] = time.Since(start)
	}
	
	return latencies, nil
}

// calculateStats computes statistical metrics from latency measurements
func calculateStats(latencies []time.Duration) BenchmarkResult {
	if len(latencies) == 0 {
		return BenchmarkResult{}
	}
	
	// Sort for percentile calculations
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})
	
	// Calculate total time
	var totalTime time.Duration
	for _, lat := range latencies {
		totalTime += lat
	}
	
	// Calculate percentiles
	p50Index := len(sorted) * 50 / 100
	p95Index := len(sorted) * 95 / 100
	p99Index := len(sorted) * 99 / 100
	
	if p50Index >= len(sorted) {
		p50Index = len(sorted) - 1
	}
	if p95Index >= len(sorted) {
		p95Index = len(sorted) - 1
	}
	if p99Index >= len(sorted) {
		p99Index = len(sorted) - 1
	}
	
	avgLatency := totalTime / time.Duration(len(latencies))
	throughput := float64(len(latencies)) / totalTime.Seconds()
	
	return BenchmarkResult{
		Iterations:  len(latencies),
		TotalTime:   totalTime,
		AvgLatency:  avgLatency,
		MinLatency:  sorted[0],
		MaxLatency:  sorted[len(sorted)-1],
		P50Latency:  sorted[p50Index],
		P95Latency:  sorted[p95Index],
		P99Latency:  sorted[p99Index],
		Throughput:  throughput,
	}
}

// runBenchmark executes a benchmark for a specific transport and operation
func runBenchmark(transport string, operation pb.RpcOperation, dataSize int, iterations int) BenchmarkResult {
	var cryptoClient *client.CryptoClient
	var err error
	
	config := client.ConnectionConfig{
		Address:        httpAddress,
		Port:           httpPort,
		SocketPath:     unixSocketPath,
		MaxMessageSize: 4 * 1024 * 1024,
		Timeout:        30 * time.Second,
	}
	
	// Create client based on transport type
	if transport == "HTTP" {
		cryptoClient, err = client.NewHTTPClient(config)
	} else {
		cryptoClient, err = client.NewUnixClient(config)
	}
	
	if err != nil {
		log.Printf("Failed to create %s client: %v", transport, err)
		return BenchmarkResult{Transport: transport, Operation: operation.String()}
	}
	defer cryptoClient.Close()
	
	// Generate test data
	data := generateTestData(dataSize)
	
	// Measure latencies
	latencies, err := measureLatencies(cryptoClient, operation, data, iterations)
	if err != nil {
		log.Printf("Benchmark failed for %s: %v", transport, err)
		return BenchmarkResult{Transport: transport, Operation: operation.String()}
	}
	
	// Calculate statistics
	result := calculateStats(latencies)
	result.Transport = transport
	result.Operation = operation.String()
	result.DataSize = dataSize
	
	return result
}

// printResults displays benchmark results in a formatted table
func printResults(results []BenchmarkResult) {
	fmt.Printf("\n=== gRPC Performance Benchmark Results ===\n\n")
	fmt.Printf("%-10s %-15s %-8s %-6s %-12s %-12s %-12s %-12s %-12s %-12s %-12s\n",
		"Transport", "Operation", "DataSize", "Iters", "AvgLatency", "MinLatency", "MaxLatency", "P50", "P95", "P99", "RPS")
	fmt.Printf("%s\n", string(make([]rune, 140)))
	for i := 0; i < 140; i++ {
		fmt.Printf("-")
	}
	fmt.Printf("\n")
	
	for _, result := range results {
		fmt.Printf("%-10s %-15s %-8d %-6d %-12s %-12s %-12s %-12s %-12s %-12s %-12.1f\n",
			result.Transport,
			result.Operation,
			result.DataSize,
			result.Iterations,
			result.AvgLatency.Round(time.Microsecond),
			result.MinLatency.Round(time.Microsecond),
			result.MaxLatency.Round(time.Microsecond),
			result.P50Latency.Round(time.Microsecond),
			result.P95Latency.Round(time.Microsecond),
			result.P99Latency.Round(time.Microsecond),
			result.Throughput,
		)
	}
	
	fmt.Printf("\n=== Performance Comparison Summary ===\n\n")
	
	// Group results by operation and data size for comparison
	comparisons := make(map[string][]BenchmarkResult)
	for _, result := range results {
		key := fmt.Sprintf("%s_%d", result.Operation, result.DataSize)
		comparisons[key] = append(comparisons[key], result)
	}
	
	for key, group := range comparisons {
		if len(group) == 2 {
			var httpResult, unixResult BenchmarkResult
			for _, r := range group {
				if r.Transport == "HTTP" {
					httpResult = r
				} else {
					unixResult = r
				}
			}
			
			if httpResult.Transport != "" && unixResult.Transport != "" {
				latencyImprovement := float64(httpResult.AvgLatency-unixResult.AvgLatency) / float64(httpResult.AvgLatency) * 100
				throughputImprovement := (unixResult.Throughput - httpResult.Throughput) / httpResult.Throughput * 100
				
				fmt.Printf("%s:\n", key)
				fmt.Printf("  Latency improvement (Unix vs HTTP): %.1f%%\n", latencyImprovement)
				fmt.Printf("  Throughput improvement (Unix vs HTTP): %.1f%%\n", throughputImprovement)
				fmt.Printf("\n")
			}
		}
	}
}

// BenchmarkHTTPvUnix compares HTTP and Unix socket performance
func BenchmarkHTTPvUnix(b *testing.B) {
	operations := []pb.RpcOperation{
		pb.RpcOperation_PING,
		pb.RpcOperation_ECC_SIGN,
		pb.RpcOperation_RSA_SIGN,
		pb.RpcOperation_AES_ENCRYPT_GCM,
	}
	
	dataSizes := []int{smallDataSize, mediumDataSize, largeDataSize}
	transports := []string{"HTTP", "Unix"}
	iterations := 1000
	
	var results []BenchmarkResult
	
	for _, transport := range transports {
		for _, operation := range operations {
			for _, dataSize := range dataSizes {
				// Skip data size for PING operation
				if operation == pb.RpcOperation_PING && dataSize != smallDataSize {
					continue
				}
				
				fmt.Printf("Running benchmark: %s - %s - %d bytes\n", transport, operation, dataSize)
				result := runBenchmark(transport, operation, dataSize, iterations)
				results = append(results, result)
			}
		}
	}
	
	printResults(results)
}

// BenchmarkPingHTTP benchmarks PING operation over HTTP
func BenchmarkPingHTTP(b *testing.B) {
	config := client.ConnectionConfig{
		Address: httpAddress,
		Port:    httpPort,
	}
	
	cryptoClient, err := client.NewHTTPClient(config)
	if err != nil {
		b.Fatalf("Failed to create HTTP client: %v", err)
	}
	defer cryptoClient.Close()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := cryptoClient.Ping(ctx)
		cancel()
		if err != nil {
			b.Fatalf("Ping failed: %v", err)
		}
	}
}

// BenchmarkPingUnix benchmarks PING operation over Unix socket
func BenchmarkPingUnix(b *testing.B) {
	config := client.ConnectionConfig{
		SocketPath: unixSocketPath,
	}
	
	cryptoClient, err := client.NewUnixClient(config)
	if err != nil {
		b.Fatalf("Failed to create Unix client: %v", err)
	}
	defer cryptoClient.Close()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := cryptoClient.Ping(ctx)
		cancel()
		if err != nil {
			b.Fatalf("Ping failed: %v", err)
		}
	}
}