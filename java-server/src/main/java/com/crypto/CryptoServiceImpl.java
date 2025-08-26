package com.crypto;

import com.crypto.proto.CryptoGrpc;
import com.crypto.proto.CryptoProto.RpcRequest;
import com.crypto.proto.CryptoProto.RpcResponse;
import com.crypto.proto.CryptoProto.RpcOperation;
import com.google.protobuf.ByteString;
import io.grpc.stub.StreamObserver;
import java.security.SecureRandom;
import java.util.logging.Logger;

/**
 * High-performance implementation of the Crypto gRPC service.
 * All operations return immediately with mock data for maximum performance testing.
 */
public class CryptoServiceImpl extends CryptoGrpc.CryptoImplBase {
    
    private static final Logger logger = Logger.getLogger(CryptoServiceImpl.class.getName());
    private static final SecureRandom random = new SecureRandom();
    
    // Pre-allocated byte arrays for common response sizes to avoid allocation overhead
    private static final byte[] EMPTY_RESPONSE = new byte[0];
    private static final byte[] ECC_SIGNATURE = new byte[64];  // 64 bytes for ECC signature
    private static final byte[] RSA_SIGNATURE = new byte[256]; // 256 bytes for RSA-2048 signature
    private static final byte[] AES_IV = new byte[16];         // 16 bytes for AES IV
    private static final byte[] AES_TAG = new byte[16];        // 16 bytes for GCM tag
    
    static {
        // Pre-fill with dummy data to avoid repeated allocations
        random.nextBytes(ECC_SIGNATURE);
        random.nextBytes(RSA_SIGNATURE);
        random.nextBytes(AES_IV);
        random.nextBytes(AES_TAG);
    }

    @Override
    public void process(RpcRequest request, StreamObserver<RpcResponse> responseObserver) {
        long startTime = System.nanoTime();
        
        try {
            RpcResponse response = processOperation(request);
            responseObserver.onNext(response);
            responseObserver.onCompleted();
        } catch (Exception e) {
            logger.severe("Error processing request: " + e.getMessage());
            RpcResponse errorResponse = RpcResponse.newBuilder()
                .setError(true)
                .setData(ByteString.copyFromUtf8("Internal server error"))
                .setElapsed(System.nanoTime() - startTime)
                .build();
            responseObserver.onNext(errorResponse);
            responseObserver.onCompleted();
        }
    }
    
    private RpcResponse processOperation(RpcRequest request) {
        long startTime = System.nanoTime();
        RpcOperation operation = request.getOperation();
        ByteString inputData = request.getData();
        ByteString inputData2 = request.getData2();
        long keySize = request.getKeySize();
        
        ByteString responseData;
        
        switch (operation) {
            case PING:
                responseData = ByteString.copyFrom(EMPTY_RESPONSE);
                break;
                
            case ECC_SIGN:
                responseData = ByteString.copyFrom(ECC_SIGNATURE);
                break;
                
            case RSA_SIGN:
                responseData = ByteString.copyFrom(RSA_SIGNATURE);
                break;
                
            case RSA_ENCRYPT:
                // Return input data size + padding (simulating PKCS#1 padding)
                responseData = createPaddedResponse(inputData, (int)keySize / 8);
                break;
                
            case RSA_DECRYPT:
                // Return original data size (remove padding simulation)
                responseData = inputData.size() > 32 ? 
                    inputData.substring(0, inputData.size() - 32) : inputData;
                break;
                
            case AES_ENCRYPT_CBC:
                // Return data + IV
                responseData = ByteString.copyFrom(
                    concatenateBytes(AES_IV, inputData.toByteArray())
                );
                break;
                
            case AES_DECRYPT_CBC:
                // Return data without IV (first 16 bytes)
                responseData = inputData.size() > 16 ? 
                    inputData.substring(16) : ByteString.copyFrom(EMPTY_RESPONSE);
                break;
                
            case AES_ENCRYPT_GCM:
                // Return data + tag
                responseData = ByteString.copyFrom(
                    concatenateBytes(inputData.toByteArray(), AES_TAG)
                );
                break;
                
            case AES_DECRYPT_GCM:
                // Return data without tag (last 16 bytes)
                responseData = inputData.size() > 16 ? 
                    inputData.substring(0, inputData.size() - 16) : 
                    ByteString.copyFrom(EMPTY_RESPONSE);
                break;
                
            default:
                throw new IllegalArgumentException("Unsupported operation: " + operation);
        }
        
        long elapsed = System.nanoTime() - startTime;
        
        return RpcResponse.newBuilder()
            .setError(false)
            .setData(responseData)
            .setElapsed(elapsed)
            .build();
    }
    
    private ByteString createPaddedResponse(ByteString input, int keyBytes) {
        // Simulate RSA padding - add random padding to reach key size
        int paddingSize = Math.max(0, keyBytes - input.size() - 11); // PKCS#1 v1.5 padding
        byte[] padding = new byte[paddingSize];
        random.nextBytes(padding);
        
        return ByteString.copyFrom(
            concatenateBytes(input.toByteArray(), padding)
        );
    }
    
    private byte[] concatenateBytes(byte[] first, byte[] second) {
        byte[] result = new byte[first.length + second.length];
        System.arraycopy(first, 0, result, 0, first.length);
        System.arraycopy(second, 0, result, first.length, second.length);
        return result;
    }
}