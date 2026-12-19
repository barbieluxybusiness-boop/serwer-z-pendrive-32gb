# PAL/DWO: orthogenetic server loop

This implementation operationalizes the PAL/DWO excerpt supplied by Dawid
Wilczyński. The linked Cloudflare Pages site was not reachable from the build
environment, so this document does not claim to reproduce its full content:
https://wid-wilczynski-orthogenesis.pages.dev/

## Verify × ship

The controller runs a cycle immediately at startup and every 15 minutes:

- **T0 — observe:** aggregate fresh node count and RAM capacity.
- **T1 — verify:** compare those measurements with the previous artifact.
- **T∞ — retain:** carry forward cycle and target-attainment counts.
- **Ship — leave residue:** append a JSONL artifact with a content hash and
  parent hash, producing an inspectable chain of prior cycles.

Artifacts are available from `GET /api/pal/latest`. A malformed record, changed
content hash, or broken parent link makes verification fail rather than being
silently accepted. The chain is integrity-checked, not cryptographically signed.
The displayed author attribution is not proof of identity.

The loop is autonomous for observation and evidence generation. It deliberately
does not mutate host configuration, execute commands, deploy services, or make
financial decisions. Any later self-improving action must have a measurable
acceptance test, a rollback, and a defined authority boundary.

## Flash-as-operational-tier measurement

Flash is a persistent storage tier, not RAM. A USB stick cannot hold 1 TB when
its physical capacity is 32 GB, and flash latency cannot be made equal to DRAM
by software. The controller measures aggregate remote RAM and flash separately.
The useful design is tiered:

1. RAM holds hot cache and in-flight work.
2. Flash stores measured, checksummed, durable data and cold pages.
3. Multiple agents can contribute their own RAM/storage, but network capacity
   remains remote and has network latency.

The benchmark records sequential throughput, durable 4 KiB write latency,
cached 4 KiB read latency, and RAM-copy baseline. It writes only a bounded,
temporary test file to a confirmed removable D: volume and emits a JSON result.
It does not claim “number one” without comparison against named devices and
reproducible workloads. Cost per GiB and energy per operation require actual
purchase-price and power measurements; those are not guessed.

PAL evidence is written once per 15-minute cycle with bounded rotation. Audit
events are written only for registration and placement previews, not every
heartbeat, to limit flash wear.
