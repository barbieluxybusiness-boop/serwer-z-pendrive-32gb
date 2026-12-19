# Public teaser — Orthogenetic Fabric

This page describes only publishable, public-safe evidence.

## Why it is different

The system is not described only as a server. It runs a repeated
**observe → verify → retain** loop:

1. measure enrolled host capacity;
2. compare it with the previous cycle;
3. append an artifact linked to the prior hash;
4. expose a transparent score and evidence ID;
5. never mutate host configuration from the observation loop.

The public version excludes node IDs, private hostnames, topology, tokens,
private keys, and configuration values. It may expose aggregate capacity and
hash-chained evidence.

## What to publish

- dashboard screenshot;
- one verified PAL cycle;
- benchmark output from one named, reproducible device;
- Ed25519 public release key fingerprint;
- signed release hash;
- license preview and 7-day evaluation terms;
- explicit scope and known limitations.

## What never to publish

- agent/admin tokens;
- private signing keys;
- TLS private keys;
- host inventory or private IP addresses;
- topology and cloud credentials;
- audit details that reveal private hostnames;
- arbitrary customer data.

## Evidence rule

Every public claim must link to:

- exact timestamp;
- exact benchmark or environment;
- public artifact hash;
- test command or source file;
- known limitations.
