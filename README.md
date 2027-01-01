# Fugetsu (風月)

**Non-Custodial Bullion Vault & Deterministic Privacy Router Protocol.**

## Core Architecture Axioms
1. **Zero Genesis Pre-Mine & 100% NAV Backing**: `FGT` vault shares have zero genesis pre-mine and are strictly backed by native hard-asset reserves (`ETH`).
2. **Passive State Machine & Low Footprint**: Immutable, maintenance-free on-chain contracts paired with a static single-binary Go client (`CGO_ENABLED=0`, `RSS <= 20 MB` enforced via `debug.SetMemoryLimit`).
3. **Non-Custodial & Native Treasury Settlement**: Zero private key custody; protocol fees settle atomically in native currency directly to an immutable `treasury` address.
4. **Zero Admin Backdoors & Zero Stablecoin Custody**: No blacklist, pause, or admin sweep functions. Incoming ERC20 tokens convert atomically into native currency via DEX router within the same transaction.
5. **2D Anti-Split Entry & Time-Decay Exit Fees**: Dynamic entry fee (`0.30%` base + 1h net-inflow slope + reserve-ratio premium, capped at `15.00%`) and holding-time exit tax (`5.00%` `<7d`, `1.00%` `7-90d`, `0.20%` `>90d`).

## Dual-Track Licensing
- `contracts/` (Solidity `^0.8.24`): **BUSL-1.1** (Change Date: `2031-01-01` -> `GPL-3.0-or-later`).
- `cmd/`, `internal/`, and root tooling (Go `1.26+`): **MIT License**.

## Build & Verify
```bash
# Run Solidity fuzz & invariant tests
cd contracts && forge test && cd ..

# Run Go unit tests & static analysis
go vet ./...
go test -v ./...

# Build static single-file binary (RSS <= 20 MB)
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/fugetsu ./cmd/fugetsu

# Run repository compliance & dual-license audit
bash scripts/audit_zero_fingerprint.sh
```

## CLI Reference (`fugetsu`)
```bash
# 1. Derive a one-time P-256 stealth recipient address & ViewTag
./bin/fugetsu keygen

# 2. Query live vault reserve & dynamic entry/exit fee rates
./bin/fugetsu quote -rpc <RPC_URL> -vault <VAULT_ADDR> -amount-wei 1000000000000000000 -account <ADDR>

# 3. Encode ABI calldata for depositNative or redeemNative
./bin/fugetsu tx -action deposit -recipient <STEALTH_ADDR> -min-out 0
./bin/fugetsu tx -action redeem -amount 1000000000000000000 -recipient <STEALTH_ADDR> -min-out 0

# 4. Stream-scan on-chain vault logs into local bbolt store
./bin/fugetsu sync -rpc <RPC_URL> -vault <VAULT_ADDR> -from 0 -filter <STEALTH_ADDR>

# 5. Inspect local bbolt receipt ledger count via cursor streaming
./bin/fugetsu status
```
