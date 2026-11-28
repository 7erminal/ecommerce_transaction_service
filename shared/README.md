# Immutable source pin: gateway go-common

**Do not edit anything in `shared/go-common/` locally, including its README,
module declaration, tests or formatting.** Integration belongs outside it.

- Source: https://github.com/7erminal/ecommerce_gateway
- Commit: `efd2a9f4596684fea300e36bded1d5fa90a2cf85`
- Commit timestamp: `2026-11-28T11:13:33Z`
- Source directory: `shared/go-common/`
- Source PR: https://github.com/7erminal/ecommerce_gateway/pull/1 (WIP at pin time)
- Module: `github.com/msys/go-common`, minimum Go **1.22**
- Imported package: `github.com/msys/go-common/trace`

All four upstream files were copied byte-for-byte. This README is outside the
copied module intentionally. The upstream README describes the module as an
extraction candidate not yet consumed by the gateway; a copy is not proof of
production gateway integration. The user explicitly approved this source pin.

| File relative to go-common | SHA-256 |
|---|---|
| go.mod | `579dedcd5afdcc281220ab49f513fc07a00413a2a4cddfd8641f84196e1a9fdc` |
| README.md | `9427a2d55c8b3971f3a92bd558a8dbedfe2acfa1a8023bf54d6b507d79200d6b` |
| trace/trace.go | `7cef2047ba6b4e25b6ccd428b3039f131edc6ae9d491f90f6d4e62a0c06d388d` |
| trace/trace_test.go | `053dc0714ace81b57be5aa4536e81d6f743e2cd8af7c0c0483fc1649347392df` |

Root `go.mod` uses `require github.com/msys/go-common v0.0.0` plus a repository-
relative replacement to this copy. `v0.0.0` is a local placeholder, **not** a
published upstream release; the immutable Git source and hashes above are the
pin. There is no machine-specific go.work or absolute-path replacement.

## Swap to the real module

The application already uses the real import path. Once the upstream module is
published, verify the chosen published commit/tag against this approved source
(or review upstream changes), replace the placeholder require with that release
or pseudo-version, remove the local `replace`, then run `go mod tidy`, root and
module tests, race checks, and deployment builds. Remove this copy only as part
of that reviewed swap. Configure private-module authentication/GOPRIVATE in the
build environment if needed, never in source or chat. Do not retag or invent a
release upstream as part of this service change.

If a module change is needed, propose it upstream and obtain approval for a new
pin; do not patch the frozen copy to make a service test pass.
