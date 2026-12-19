# Owner operator guide

This guide separates owner secrets from public artifacts.

## Secret boundaries

Store outside Git and outside the USB:

- Ed25519 private signing key;
- agent and admin bearer tokens;
- TLS private keys;
- host inventory;
- network topology;
- payment-provider credentials.

The public repository contains only example names and placeholders.

## First release

1. Generate an Ed25519 keypair on an owner-controlled, offline machine.
2. Secure the private key with filesystem encryption and a separate backup.
3. Share the public key fingerprint through a trusted out-of-band channel.
4. Build a fresh server and a verifier pinned to that public key.
5. Sign the exact server binary.
6. Verify the signature before copying it to any installation media.
7. Publish only the signature and public fingerprint, never the private key.

## Starting from USB

On Windows, run `scripts/windows/Prepare-D.ps1` to copy a verified release to
the selected drive. Open Command Prompt in the USB drive's `Serwer32GB` folder
and type `ORTEKK` (or double-click `Start-ORTEKK-OS-SI.bat`) to start the
loopback-only server and open its dashboard. In the dashboard terminal, `ORTEKK`
prints the ready state and tree. Keep the drive connected while the server
binary is running. The app deliberately does not auto-execute when media is
inserted; do not enable legacy USB autorun or bypass Windows security prompts.

## Trial boundary

The repository does not include payment enforcement or provider integration.
The seven-day evaluation is a draft commercial term, not an active gate.
No $5 credit request is sent unless the owner provides the operator, account,
and approved application details.

## Evidence review

Before a public release, check:

- PAL hash chain verifies;
- dashboard score formula is visible;
- benchmark identifies the actual hardware;
- private data is absent;
- signed release verifies on a clean machine;
- limitations are written beside the claim.
