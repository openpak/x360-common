# Changelog

- 2026-11-29: v0.10.0 kdc: TGS-REQ authenticator subkey (`auth[6]`, card #112) is now supported per RFC 4120 and RFC 4757:
  a valid RC4-HMAC (etype 23, 16-byte) subkey encrypts `EncTGSRepPart` under `subkey` with RC4-HMAC usage `T=8` (RFC 4757
  section 3 maps both RFC 4120 usages 8 and 9 to 8) while padata 0xCE/0xD6/0xD7 remain under `D(TGT session key, nonce)`.
  Malformed or non-RC4 subkeys are rejected.

- 2026-11-09: v0.9.0 kdc: the TGS reply's D7 record carries every signed-in user's Live privileges (multiplayer sessions 254,
  communications 252, profile viewing 249, user-created content 247, purchase content 245, presence 244; no friends-only
  restrictions), in the layout XAM 17559 reads (shared word at 0x58, per-user words at 0x28 + 12*user). Before, every user had
  an empty privilege map, so titles greyed out online play (Minecraft "Online game", card #163).

- 2026-11-04: v0.8.0 kdc: `Store.EraseAccount(ctx, accountID)` removes every console account paired to an OpenPak account
  (certificate, issued key, core link ids; the Postgres store is re-read first) for the erasure of card #120. Idempotent.

- 2026-11-04: v0.7.0 erase: the account-erasure endpoint of card #120 (`DELETE /internal/accounts/{account_id}/data`, bearer
  `ACCOUNT_ERASE_KEY`, listener `ERASE_ADDR` default `:9099`, nothing served while the key is unset, one `account erased` log line).
  xuacsapi: `AccountXUIDs` (every XUID xuacs holds for an account, no allocation).

- 2026-11-03: v0.6.0 kdc: the account store can live in Postgres (`kdc.OpenPGStore`, schema `x360_kdc`, document `accounts`):
  one-time import of `accounts.json` (file left in place), `Reload` for read-only users (the gateway), `Close`. The file store
  stays for tests. pgstate.Open uses a schema that already exists without issuing CREATE SCHEMA, so a role without CREATE
  on the database can use a schema made for it.

- 2026-11-03: v0.5.1 kdc.Server: every datagram line (answered, rejected, recorded) carries `ms`, the handling time.

- 2026-11-03: v0.5.0 httplog: one stderr line per request, `http <method> <path> -> <status> <duration>ms`, and
  `httplog.Command` for UDP/TCP commands. Never the query, headers, cookies, tokens or bodies; `/healthz` skipped;
  the status writer keeps Flusher, Hijacker and ResponseController working.

- 2026-11-03: v0.4.0 pgstate: Postgres document store (one schema per service, pool of 2, refuses an empty URL) so
  service state lives in the database, not in files.

- 2026-11-02: v0.3.0 accountcore: ListIncomingRequests, ListOutgoingRequests, Block and Unblock clients.

- 2026-11-01: v0.2.0 xuacsapi: client for x360-xuacs's internal identity API (identity, online XUID, XUID to
  account, console profiles, WLID CA), used by the services split out of xuacs.

- 2026-10-20: read account-core birthdays for native age policy, requiring an active matching account.

- 2026-10-20: Social.ListFriends, ListBlocks and discovery-enforcement clients.

- 2026-10-19: Media.GetAvatar client for account avatars.

- 2026-10-19: compare decimal REST path XUIDs with hexadecimal token claims, retaining hexadecimal
  diagnostic paths and checking the full uint64 range.

- 2026-10-18: split out of x360-kdc v0.8.14 (history kept): `kdc`, `accountcore`, `config`, `der`,
  `rc4hmac`, plus the new `wire` package (the account/users header names, formerly constants of the
  gateway package). Import path `github.com/openpak/x360-common/<package>`.
- 2026-10-18: `kdc` D7 record: the LE u32 at 0x98 now carries the TGS request's title id (it was zero). The console's
  logon engine stores it as the title of the services in that ticket; its token service (XSTS, REST data recovery)
  stays pending until the service-12 title equals the running title.
- 2026-10-18: new `xstoken` package: the token x360-xsts issues and the REST services verify (Claims, Signer,
  FromAuthorization), moved out of x360-xsts.
