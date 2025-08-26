package test

import (
	"context"
	"testing"
	"time"

	"github.com/crypto/client/client"
	pb "github.com/crypto/client/proto"
)

const (
	httpAddress    = "localhost"
	httpPort       = 9090
	unixSocketPath = "/tmp/crypto.sock"
)

func TestHTTPConnection(t *testing.T) {
	config := client.ConnectionConfig{
		Address: httpAddress,
		Port:    httpPort,
		Timeout: 5 * time.Second,
	}
	
	httpClient, err := client.NewHTTPClient(config)
	if err != nil {
		t.Fatalf("Failed to create HTTP client: %v", err)
	}
	defer httpClient.Close()
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	// Test PING operation
	resp, err := httpClient.Ping(ctx)
	if err != nil {
		t.Fatalf("HTTP Ping failed: %v", err)
	}
	
	if resp.Error {
		t.Fatalf("HTTP Ping returned error: %s", string(resp.Data))
	}
	
	t.Logf("HTTP Ping successful - Elapsed: %d ns", resp.Elapsed)
}

func TestUnixConnection(t *testing.T) {
	config := client.ConnectionConfig{
		SocketPath: unixSocketPath,
		Timeout:    5 * time.Second,
	}
	
	unixClient, err := client.NewUnixClient(config)
	if err != nil {
		t.Fatalf("Failed to create Unix client: %v", err)
	}
	defer unixClient.Close()
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	// Test PING operation
	resp, err := unixClient.Ping(ctx)
	if err != nil {
		t.Fatalf("Unix Ping failed: %v", err)
	}
	
	if resp.Error {
		t.Fatalf("Unix Ping returned error: %s", string(resp.Data))
	}
	
	t.Logf("Unix Ping successful - Elapsed: %d ns", resp.Elapsed)
}

func TestAllOperations(t *testing.T) {
	config := client.ConnectionConfig{
		Address: httpAddress,
		Port:    httpPort,
		Timeout: 5 * time.Second,
	}
	
	httpClient, err := client.NewHTTPClient(config)
	if err != nil {
		t.Fatalf("Failed to create HTTP client: %v", err)
	}
	defer httpClient.Close()
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	testData := []byte("Hello, gRPC!")
	keyData := []byte("1234567890123456") // 16-byte key for AES
	
	tests := []struct {
		name string
		op   func() (*pb.RpcResponse, error)
	}{
		{"PING", func() (*pb.RpcResponse, error) {
			return httpClient.Ping(ctx)
		}},
		{"ECC_SIGN", func() (*pb.RpcResponse, error) {
			return httpClient.ECCSign(ctx, testData, 256)
		}},
		{"RSA_SIGN", func() (*pb.RpcResponse, error) {
			return httpClient.RSASign(ctx, testData, 2048)
		}},
		{"RSA_ENCRYPT", func() (*pb.RpcResponse, error) {
			return httpClient.RSAEncrypt(ctx, testData, 2048)
		}},
		{"RSA_DECRYPT", func() (*pb.RpcResponse, error) {
			return httpClient.RSADecrypt(ctx, testData, 2048)
		}},
		{"AES_ENCRYPT_CBC", func() (*pb.RpcResponse, error) {
			return httpClient.AESEncryptCBC(ctx, testData, keyData)
		}},
		{"AES_DECRYPT_CBC", func() (*pb.RpcResponse, error) {
			return httpClient.AESDecryptCBC(ctx, testData, keyData)
		}},
		{"AES_ENCRYPT_GCM", func() (*pb.RpcResponse, error) {
			return httpClient.AESEncryptGCM(ctx, testData, keyData)
		}},
		{"AES_DECRYPT_GCM", func() (*pb.RpcResponse, error) {
			return httpClient.AESDecryptGCM(ctx, testData, keyData)
		}},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resp, err := test.op()
			if err != nil {
				t.Fatalf("%s failed: %v", test.name, err)
			}
			
			if resp.Error {
				t.Fatalf("%s returned error: %s", test.name, string(resp.Data))
			}
			
			t.Logf("%s successful - Elapsed: %d ns, Response size: %d bytes", 
				test.name, resp.Elapsed, len(resp.Data))
		})
	}
}