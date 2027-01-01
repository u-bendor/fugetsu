# Fugetsu (風月)

Non-Custodial Bullion Vault & Deterministic Privacy Router Protocol.

## Architecture Overview
- **On-Chain Vault (`contracts/`, BUSL-1.1)**: Passive, non-upgradeable Solidity (`^0.8.24`) state machine with zero genesis pre-mine, zero admin blacklist/pause controls, atomic ERC20-to-native conversion (zero static stablecoin custody), 1-hour net-inflow slope dynamic entry fees, and time-decay exit fees.
- **Local Client (`cmd/`, `internal/`, MIT)**: Pure Go (`CGO_ENABLED=0`) static binary with bounded memory footprint (`RSS <= 20 MB`), embedded `bbolt` cursor-streamed storage, and standard-library ECDH one-time recipient address derivation.

## Quick Build & Verify
```bash
# Test smart contracts
cd contracts && forge test && cd ..

# Build static Go client
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/fugetsu ./cmd/fugetsu
./bin/fugetsu keygen
```
