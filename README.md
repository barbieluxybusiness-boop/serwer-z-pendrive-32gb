# DWO · Orthogenetic Fabric

**Verify × ship. Every cycle leaves evidence.**

PAL/DWO-inspired infrastructure prototype by **Dawid Wilczyński**. One portable control point; a measured fabric across explicitly enrolled hosts.

## Live proof dashboard

Start locally with `make run`, then open `http://127.0.0.1:8080`. The score is a
transparent prototype measure: 40% verified artifact integrity, 30% cycle
continuity (96 cycles = one day), 30% progress toward 1 TB of available RAM
across live hosts. It is **not** a storage benchmark or an industry ranking.

The dashboard reports live hosts, remote RAM/flash, latest PAL artifact ID,
parent hash, SHA-256, cycle timestamp, and the score formula. Remote views
require the admin token; only a session-scoped browser token is used.

On Windows, after preparing a verified USB release, open Command Prompt in
the USB drive's `Serwer32GB` folder and type `ORTEKK`; this runs the fixed
`ORTEKK.bat` launcher, starts the loopback-only server, and opens the dashboard.
You can also double-click `Start-ORTEKK-OS-SI.bat`. USB insertion does not
auto-execute programs; this is intentional, and the launcher does not bypass
that OS security boundary. In the dashboard terminal, typing `ORTEKK` displays
the ready state and civilization tree.

## What is real today

- Go controller and low-overhead Windows/Linux telemetry agent.
- Authenticated heartbeats, cell inventory, live RAM/flash capacity.
- Continuous T0/T1/T∞ evidence cycles with linked, hash-verified artifacts.
- Signed-release verification and USB benchmark scripts.
- A bounded, local civilization-tree simulation with autonomous growth,
  per-branch ORTEKK vocabularies, and a natural-language terminal.

This is a prototype. It does not turn a USB stick into RAM, dispatch arbitrary
remote commands, run civilization processes on enrolled hosts, or yet provide
general AI, high availability, production licensing, or payment processing.
The civilization tree is capped at 31 logical branches and depth 4; its local
rule interpreter only supports listing, status, pause/resume, and branch
creation. ORTEKK throughput gains are not established; no 50% improvement is
claimed. See [the safety boundaries](docs/architecture.md#bounded-civilization-simulation).

## Owner-only release signing

Only the Ed25519 private key held offline by the owner can authorize releases.
The installer rejects binaries without a valid signature. The public verifier
key must be pinned from a trusted owner-provided source; do not generate or
store the private key in this repository or on the USB. Release instructions:
[`docs/operator-guide.md`](docs/operator-guide.md).

## Private by default

Host inventories, topology, credentials, certificates, and production
configuration are excluded by `.gitignore`. Keep security based on access
controls and signatures—not obscurity. Product architecture and verifiable
evidence remain inspectable.

## Evaluation and business model

Draft terms describe a seven-day evaluation followed by a paid license.
Payment provider, price, technical enforcement, and any $5 credit request are
not configured or submitted. No charge or external application is made by
this repository.

## Technical documentation

- [PAL/DWO evidence loop](docs/pal.md)
- [Cluster architecture and safety boundaries](docs/architecture.md)
- [Public teaser scope](docs/public-teaser.md)
- [Owner/operator guide](docs/operator-guide.md)
- [Measured local benchmark](benchmarks/2026-12-19.md)
- [License draft](LICENSE)
