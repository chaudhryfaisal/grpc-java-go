implement following protobuf in java as a server and golang as a client
generate minimal example with mock resposness other than elapsed time
java should be lightweight and maximum performance
both java and golang should support http:// and unix://

write benchmark in golang to benchmark both http:// and unix://

```proto
syntax = "proto3";

service Crypto {
  rpc Process(RpcRequest) returns (RpcResponse);
}

enum RpcOperation {
  PING = 0;
  ECC_SIGN = 1;
  RSA_SIGN = 2;
  RSA_ENCRYPT = 3;
  RSA_DECRYPT = 4;
  AES_ENCRYPT_CBC = 5;
  AES_DECRYPT_CBC = 6;
  AES_ENCRYPT_GCM = 7;
  AES_DECRYPT_GCM = 8;
}

message RpcRequest {
  RpcOperation operation = 1;
  uint64 key_size = 2;
  bytes data = 3;
  bytes data_2 = 4;
}

message RpcResponse {
  bool error = 1;
  bytes data = 2;
  uint64 elapsed = 3; // elapsed time for the request
}
```