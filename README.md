# gopurs-node-http

Go adaptation of the `Node.HTTP` and `Node.HTTPS` PureScript library
(`purescript-node-http`). The public API is in `src/Node/`; the sibling `.go`
files supply the Go FFI backed by Go's `net/http` and `crypto/tls` packages,
and the `.js` files keep JavaScript FFI parity.

## Local Go development

This checkout is part of the gopurs library family. Use the
[local Go development guide](../gopurs/README.md#develop-one-library-locally)
for toolchain setup, sibling dependencies, Spago configuration (`spago.yaml`),
and Go commands. Run the native response preflight and PureScript test suite
(`Test.Main`) with:

```sh
./bin/test
./bin/test --dev
```

Before compilation, `bin/test` runs `test/https-response-native.mjs` against
the Go HTTPS response wrapper and sibling `EventEmitter` source. It checks body
delivery, empty responses, read errors, chunk ownership, and one-time startup.
Set `GOPURS_NATIVE_TEST_RACE=1` to enable Go race detection.

`bin/test` executes the compiled test binary through `test/https-fixture.mjs`,
which starts an independent local HTTPS server on an ephemeral loopback port,
trusts its test certificate only in the child process, and asserts status,
body, and cookie handling without calling public endpoints. See
[test/fixtures/README.md](test/fixtures/README.md) for fixture details.

## Overview

Provides bindings for Node's
[HTTP](https://nodejs.org/api/http.html) and
[HTTPS](https://nodejs.org/api/https.html) APIs, including HTTP/HTTPS servers,
client requests, upgrades, incoming messages, outgoing messages, and server
responses.

## Documentation

Module documentation is [published on Pursuit](https://pursuit.purescript.org/packages/purescript-node-http).
