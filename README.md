<div align="center"> <a href="https://flare.network/" target="blank"> <img src="https://content.flare.network/Flare-2.svg" width="300" alt="Flare Logo" /> </a> <br /> <a href="CONTRIBUTING.md">Contributing</a> · <a href="SECURITY.md">Security</a> · <a href="CHANGELOG.md">Changelog</a> </div>

# Go Flare Common V1

[![Go Reference](https://pkg.go.dev/badge/github.com/flare-foundation/go-flare-common.svg)](https://pkg.go.dev/github.com/flare-foundation/go-flare-common@v1.6.0)

Golang packages that are used across multiple Flare projects.

Contains the following packages:

- abicoder: generic ABI encoding and decoding utilities
- call: HTTP POST request utilities with retry support
- contracts: [abigen](https://geth.ethereum.org/docs/tools/abigen) bindings for Flare contracts
  - v2: the same bindings generated with `abigen --v2` (see [Contract bindings](pkg/contracts/README.md))
- convert: type conversion utilities for common Go and Ethereum types
- database: connecting to and reading from the Flare's c-chain indexer database
- encoding: signature encoding and transformation for Flare protocol finalization
- errs: marking errors transient for the layers that retry
- events: parsing event logs as stored in Flare's c-chain indexer database
- health: named dependency checks and the /health endpoint of a service
- heapt: generically typed heap implementation based on "container/heap"
- logger: structured logging to standard output in console or JSON format, or through a slog.Handler to any writer
- merkle: Merkle tree implementation as used by Flare's protocols
- panics: turning panics into errors
- payload: working with transaction inputs for Submission smart contract
- policy: storing and parsing signing policies
- priority: heap implementation of a priority queue with two lanes
- queue: channel implementation of a priority queue with two lanes
- random: cryptographic random value generation utilities
- retry: retried execution of a function
- safe: offline verification of Safe (Gnosis Safe) EIP-712 transaction signatures
- safeurl: HTTP client utilities that guard against SSRF attacks
- signing: domain-prefixed payload hashing for signed protocol messages
- storage: an implementation of a cyclic storage
- tee
  - attestation: working with JWT tokens carrying Google Cloud TEE attestations
  - instruction: working with TEE instructions
  - op: opTypes and opCommands
  - signer: signer server for remote ETH messages signing and decrypting
  - structs: ABI argument definitions for TEE instructions events, FDC2 requests and attestations
  - xrpl: XRPL payment transaction construction for TEE instructions
- toml: reading toml files
- voters: working with Flare entities
- xrpl
  - address: XRPL addresses, account ID, and public keys
  - aggregator: working with XRPL multisig
  - base58: base58 encoding with XRPL or custom alphabet
  - check: XRPL account verification for multi-signature configuration
  - defs: XRPL protocol field definitions and binary serialization metadata
  - encoding: encoding and decoding XRPL transactions
  - hash: hashes used in XRPL
  - signing: signing of XRPL transactions
    - ed25519
    - secp256k1
    - seed: decoding rippled-native family seeds
    - signer: working with XRPL signer items
    - utils: preparing transaction messages for signing
  - transactions: XRPL transaction construction and validation
