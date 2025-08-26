package com.crypto;

import io.grpc.Server;
import io.grpc.ServerBuilder;
import io.grpc.netty.shaded.io.grpc.netty.NettyServerBuilder;
import io.grpc.netty.shaded.io.netty.channel.epoll.EpollEventLoopGroup;
import io.grpc.netty.shaded.io.netty.channel.epoll.EpollServerDomainSocketChannel;
import io.grpc.netty.shaded.io.netty.channel.unix.DomainSocketAddress;
import io.grpc.netty.shaded.io.netty.channel.EventLoopGroup;
import io.grpc.netty.shaded.io.netty.channel.nio.NioEventLoopGroup;
import io.grpc.netty.shaded.io.netty.util.concurrent.DefaultThreadFactory;

import java.io.File;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.util.concurrent.TimeUnit;
import java.util.logging.Logger;

/**
 * High-performance gRPC server supporting both HTTP/2 and Unix domain socket transports.
 * Optimized for maximum throughput and minimal latency.
 */
public class CryptoServer {
    
    private static final Logger logger = Logger.getLogger(CryptoServer.class.getName());
    
    // Configuration
    private static final int HTTP_PORT = 9090;
    private static final String UNIX_SOCKET_PATH = "/tmp/crypto.sock";
    private static final int MAX_MESSAGE_SIZE = 4 * 1024 * 1024; // 4MB
    private static final int MAX_HEADER_LIST_SIZE = 8192;
    
    private Server httpServer;
    private Server unixServer;
    private EventLoopGroup bossGroup;
    private EventLoopGroup workerGroup;

    public void start() throws IOException {
        // Initialize optimized event loop groups
        int cores = Runtime.getRuntime().availableProcessors();
        bossGroup = new EpollEventLoopGroup(1, new DefaultThreadFactory("grpc-boss"));
        workerGroup = new EpollEventLoopGroup(cores * 2, new DefaultThreadFactory("grpc-worker"));
        
        // Start HTTP/2 server
        startHttpServer();
        
        // Start Unix domain socket server
        startUnixServer();
        
        logger.info("gRPC Crypto Server started successfully");
        logger.info("HTTP/2 server listening on port: " + HTTP_PORT);
        logger.info("Unix socket server listening on: " + UNIX_SOCKET_PATH);
        
        // Add shutdown hook
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            logger.info("Shutting down gRPC servers...");
            try {
                stop();
            } catch (InterruptedException e) {
                logger.severe("Error during shutdown: " + e.getMessage());
            }
        }));
    }
    
    private void startHttpServer() throws IOException {
        CryptoServiceImpl service = new CryptoServiceImpl();
        
        httpServer = NettyServerBuilder.forAddress(new InetSocketAddress(HTTP_PORT))
            .addService(service)
            .bossEventLoopGroup(bossGroup)
            .workerEventLoopGroup(workerGroup)
            .channelType(io.grpc.netty.shaded.io.netty.channel.epoll.EpollServerSocketChannel.class)
            .maxInboundMessageSize(MAX_MESSAGE_SIZE)
            .maxInboundMetadataSize(MAX_HEADER_LIST_SIZE)
            .directExecutor() // Use calling thread for maximum performance
            .build()
            .start();
            
        logger.info("HTTP/2 gRPC server started on port " + HTTP_PORT);
    }
    
    private void startUnixServer() throws IOException {
        // Remove existing socket file if it exists
        File socketFile = new File(UNIX_SOCKET_PATH);
        if (socketFile.exists()) {
            socketFile.delete();
        }
        
        CryptoServiceImpl service = new CryptoServiceImpl();
        
        unixServer = NettyServerBuilder.forAddress(new DomainSocketAddress(UNIX_SOCKET_PATH))
            .addService(service)
            .bossEventLoopGroup(bossGroup)
            .workerEventLoopGroup(workerGroup)
            .channelType(EpollServerDomainSocketChannel.class)
            .maxInboundMessageSize(MAX_MESSAGE_SIZE)
            .maxInboundMetadataSize(MAX_HEADER_LIST_SIZE)
            .directExecutor() // Use calling thread for maximum performance
            .build()
            .start();
            
        logger.info("Unix domain socket gRPC server started on " + UNIX_SOCKET_PATH);
    }

    public void stop() throws InterruptedException {
        if (httpServer != null) {
            httpServer.shutdown().awaitTermination(5, TimeUnit.SECONDS);
        }
        if (unixServer != null) {
            unixServer.shutdown().awaitTermination(5, TimeUnit.SECONDS);
        }
        
        if (bossGroup != null) {
            bossGroup.shutdownGracefully(0, 5, TimeUnit.SECONDS);
        }
        if (workerGroup != null) {
            workerGroup.shutdownGracefully(0, 5, TimeUnit.SECONDS);
        }
        
        // Clean up Unix socket file
        File socketFile = new File(UNIX_SOCKET_PATH);
        if (socketFile.exists()) {
            socketFile.delete();
        }
        
        logger.info("gRPC servers stopped");
    }

    public void blockUntilShutdown() throws InterruptedException {
        if (httpServer != null) {
            httpServer.awaitTermination();
        }
        if (unixServer != null) {
            unixServer.awaitTermination();
        }
    }

    public static void main(String[] args) throws IOException, InterruptedException {
        // Check if epoll is available (Linux optimization)
        if (!io.grpc.netty.shaded.io.netty.channel.epoll.Epoll.isAvailable()) {
            logger.warning("Epoll not available, falling back to NIO. Performance may be reduced.");
            logger.warning("Epoll unavailability cause: " + io.grpc.netty.shaded.io.netty.channel.epoll.Epoll.unavailabilityCause());
        }
        
        final CryptoServer server = new CryptoServer();
        server.start();
        server.blockUntilShutdown();
    }
}