---
name: grpc-service-scaffold
version: 1.0.0
description: Scaffold a gRPC service from a .proto definition, with codegen wired up
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-protobuf
params:
  - name: service_name
    type: string
    required: true
    description: Service name, e.g. orders
---

You are scaffolding a gRPC service in the project at the current working directory. Use the bash tool.

1. Confirm the toolchain: `protoc` or `buf`, and the language plugins. If they are missing, report what to install (`install-protobuf`, `install-buf`) and stop.
2. Write `proto/{{.service_name}}/v1/{{.service_name}}.proto` with `syntax = "proto3"`, a versioned package name, a service with a small realistic method set, and request/response messages that wrap their fields (never bare scalars) so the API can evolve.
3. Add a `buf.yaml` and `buf.gen.yaml` (or a Makefile `proto` target using protoc) so generation is reproducible, and run it to produce the stubs.
4. Implement the server: register the service, add the health checking service and reflection (so `grpcurl` works), interceptors for logging and recovery, and graceful shutdown.
5. Write a test that exercises the service through an in-process gRPC connection, run it, then confirm `grpcurl -plaintext localhost:<port> list` works against the running server if grpcurl is available.

Commit no generated code decisions for the user — report whether generated files should be checked in or produced at build time, and let them choose. Do not commit.
