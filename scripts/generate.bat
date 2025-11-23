@echo off
echo Generating gRPC code...

if not exist pkg\pb mkdir pkg\pb


protoc --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. pkg\pb\file_service.proto

echo gRPC code generated successfully!