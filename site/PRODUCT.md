# Product

<!-- impeccable:product-schema 1 -->

Inferred from the owner's written brief of 30 December 2026 and `../docs/PROTOCOL.md`; no interview was held.

## Platform

web

## Stack

Static HTML rendered by a Bun script, hand written CSS, GSAP for the drawn session, one Cloudflare Worker with a Durable Object. No framework.

## Users

Two people who already know each other and want to talk without leaving a record. They are comfortable enough to paste one line into a terminal, often for the first time, mostly on Windows. A second reader is careful about security and wants to check the design before trusting it.

## Product Purpose

SafeComms is a command line chat for exactly two people. The site gets it installed in one line, solves what goes wrong on Windows, and explains the design with its limits. The same Worker introduces the two computers to each other.

## Positioning

Two people type the same 16 words within the same 30 seconds and are connected directly. There is no account, no relay and no history.

## Operating Context

Words are shared in person or on a call. Both sides open a terminal (cmd, PowerShell, Windows Terminal, a macOS or Linux shell), press Enter together, compare four seal words if they want, talk, and burn the session.

## Capabilities and Constraints

- Direct WebRTC data channel; sessions fail on networks that block it. No relay on purpose.
- X25519 with ML-KEM-768 (FIPS 203), a key from the words by Argon2id, ChaCha20-Poly1305 records with a key that moves after every message.
- Text and files up to 256 MiB, previews in the terminal, `/open` from memory, `/save` to disk, `/cancel` to stop one that is moving. Up to four extra direct connections carry files.
- English and Bahasa Indonesia since 0.3.0: `L` on the home screen, `--lang` or `SAFECOMMS_LANG`, else the system language, never saved. Chat commands have names in both languages and all work in either. Two lists of 2048 words; the 16 words come from one of them.
- Updates itself from GitHub releases at start, checked by SHA-256, off with `--no-update` or `SAFECOMMS_NO_UPDATE=1`. This and `/save` are the only writes to disk.
- The rendezvous sees two IP addresses and a daily channel name. It stores and logs nothing.
- Undecided: code signing and an outside audit. Neither exists today and the site says so.

## Brand Commitments

- The genre of a declassified file and a signals console, with markings of SafeComms' own. Never the name, seal, initials or classification marking of a real agency or government, and no militarist insignia.
- Indonesian first, casual "gw" and "lu"; English under `/en/`.

## Evidence on Hand

The protocol document and the source code. There are no users, quotes, audits or benchmarks to cite, and none may be invented.

## Product Principles

1. Claim only what the code does.
2. The limits are as easy to find as the promises.
3. The one line that installs it is always within reach.
4. Every error message has an answer that can be copied.

## Accessibility & Inclusion

WCAG 2.2 AA contrast, full keyboard use, complete without JavaScript, still with reduced motion, from 320 px to 2560 px.
