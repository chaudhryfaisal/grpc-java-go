package client

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	pb "github.com/crypto/client/proto"
)

// CryptoClient wraps the gRPC client with connection management
type CryptoClient struct {
	conn   *grpc.ClientConn
	client pb.CryptoClient
}

// ConnectionConfig holds configuration for client connections
type ConnectionConfig struct {
	// For HTTP connections
	Address string
	Port    int
	
	// For Unix socket connections
	SocketPath string
	
	// Connection options
	MaxMessageSize int
	Timeout        time.Duration
}

// NewHTTPClient creates a new client connected via HTTP/2
func NewHTTPClient(config ConnectionConfig) (*CryptoClient, error) {
	address := fmt.Sprintf("%s:%d", config.Address, config.Port)
	
	// Set default values
	if config.MaxMessageSize == 0 {
		config.MaxMessageSize = 4 * 1024 * 1024 // 4MB
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	
	// Create connection with optimized options
	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(config.MaxMessageSize),
			grpc.MaxCallSendMsgSize(config.MaxMessageSize),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to HTTP server: %v", err)
	}
	
	client := pb.NewCryptoClient(conn)
	return &CryptoClient{
		conn:   conn,
		client: client,
	}, nil
}

// NewUnixClient creates a new client connected via Unix domain socket
func NewUnixClient(config ConnectionConfig) (*CryptoClient, error) {
	// Set default values
	if config.MaxMessageSize == 0 {
		config.MaxMessageSize = 4 * 1024 * 1024 // 4MB
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	
	// Custom dialer for Unix domain sockets
	dialer := func(ctx context.Context, addr string) (net.Conn, error) {
		return net.Dial("unix", config.SocketPath)
	}
	
	// Create connection with Unix socket dialer
	conn, err := grpc.Dial("unix://"+config.SocketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(dialer),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(config.MaxMessageSize),
			grpc.MaxCallSendMsgSize(config.MaxMessageSize),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Unix socket server: %v", err)
	}
	
	client := pb.NewCryptoClient(conn)
	return &CryptoClient{
		conn:   conn,
		client: client,
	}, nil
}

// Process sends a crypto operation request to the server
func (c *CryptoClient) Process(ctx context.Context, req *pb.RpcRequest) (*pb.RpcResponse, error) {
	return c.client.Process(ctx, req)
}

// Close closes the client connection
func (c *CryptoClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Ping sends a simple ping request to test connectivity
func (c *CryptoClient) Ping(ctx context.Context) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_PING,
		KeySize:   0,
		Data:      nil,
		Data_2:    nil,
	}
	return c.Process(ctx, req)
}

// ECCSign sends an ECC signing request
func (c *CryptoClient) ECCSign(ctx context.Context, data []byte, keySize uint64) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_ECC_SIGN,
		KeySize:   keySize,
		Data:      data,
		Data_2:    nil,
	}
	return c.Process(ctx, req)
}

// RSASign sends an RSA signing request
func (c *CryptoClient) RSASign(ctx context.Context, data []byte, keySize uint64) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_RSA_SIGN,
		KeySize:   keySize,
		Data:      data,
		Data_2:    nil,
	}
	return c.Process(ctx, req)
}

// RSAEncrypt sends an RSA encryption request
func (c *CryptoClient) RSAEncrypt(ctx context.Context, data []byte, keySize uint64) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_RSA_ENCRYPT,
		KeySize:   keySize,
		Data:      data,
		Data_2:    nil,
	}
	return c.Process(ctx, req)
}

// RSADecrypt sends an RSA decryption request
func (c *CryptoClient) RSADecrypt(ctx context.Context, data []byte, keySize uint64) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_RSA_DECRYPT,
		KeySize:   keySize,
		Data:      data,
		Data_2:    nil,
	}
	return c.Process(ctx, req)
}

// AESEncryptCBC sends an AES CBC encryption request
func (c *CryptoClient) AESEncryptCBC(ctx context.Context, data []byte, key []byte) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_AES_ENCRYPT_CBC,
		KeySize:   uint64(len(key) * 8), // Key size in bits
		Data:      data,
		Data_2:    key,
	}
	return c.Process(ctx, req)
}

// AESDecryptCBC sends an AES CBC decryption request
func (c *CryptoClient) AESDecryptCBC(ctx context.Context, data []byte, key []byte) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_AES_DECRYPT_CBC,
		KeySize:   uint64(len(key) * 8), // Key size in bits
		Data:      data,
		Data_2:    key,
	}
	return c.Process(ctx, req)
}

// AESEncryptGCM sends an AES GCM encryption request
func (c *CryptoClient) AESEncryptGCM(ctx context.Context, data []byte, key []byte) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_AES_ENCRYPT_GCM,
		KeySize:   uint64(len(key) * 8), // Key size in bits
		Data:      data,
		Data_2:    key,
	}
	return c.Process(ctx, req)
}

// AESDecryptGCM sends an AES GCM decryption request
func (c *CryptoClient) AESDecryptGCM(ctx context.Context, data []byte, key []byte) (*pb.RpcResponse, error) {
	req := &pb.RpcRequest{
		Operation: pb.RpcOperation_AES_DECRYPT_GCM,
		KeySize:   uint64(len(key) * 8), // Key size in bits
		Data:      data,
		Data_2:    key,
	}
	return c.Process(ctx, req)
}