# ACInf-GO

A Go reimplementation of the [Ace Combat Infinity local server](https://github.com/Optimus1200/Ace_Combat_Infinity_Campaign_Patch_and_Local_Server).

## Why?

I wanted to play Ace Combat Infinity on my CachyOS machine, so I decided to create a cross-platform version of the server.

## Differences from the original

Functionally, this implementation is nearly identical to the original. Notable differences:

- Does not write log file to disk.
- The occasional unexpected client disconnections present in the original server do not occur in this version.

# Build

To build the server, you need Go installed on your system. Then, run the following command from the repository root:

```bash
go build ./cmd/acs
```

# Getting started

1. Follow steps 1–8 from [the original repository's instructions](https://github.com/Optimus1200/Ace_Combat_Infinity_Campaign_Patch_and_Local_Server?tab=readme-ov-file#getting-started).
2. Build the binary (if you haven't already).
3. Launch the `acs` executable.
4. Start the RPCN service.
5. Launch the game using RPCS3.
