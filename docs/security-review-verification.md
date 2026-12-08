# Security and Concurrency Review Verification

Baseline: `cf8051d5a4ce9c073405093ea1b947b333014705` (`chore: replace repository history with clean snapshot`).

This matrix records the verification and repair of the findings from the static security review. Unit, contract, and race tests were added where the behavior can be exercised without a live SAP GUI session. COM-dependent behavior is marked **live SAP pending** rather than claimed as runtime-verified.

## Verification summary

| ID | Finding | Resolution / verification | Status |
|---|---|---|---|
| S1 | Password exposed through `login_to_sap`, `login_guide`, and plaintext YAML | Removed password/client/user overrides from MCP login schemas; login now resolves an exact configured system server-side. Added `passwordEnv`; plaintext YAML password is ignored and validation requires a resolved value. | Verified by config/contract tests |
| S2 | Audit redaction missed prompt and generic text payloads | Recursive redaction covers prompt/tool requests, nested maps, sensitive keys, and confirmation tokens. Result content is metadata-only by default and external result files are redacted. | Verified by unit tests |
| S3 | No read-only or allowlist enforcement | `serverMode` defaults to `readonly`; MCP middleware and worker dispatch both reject writes. Configured login is the only write exception and its identity is checked against config. | Verified by policy tests; live SAP pending |
| S4 | SID substring match, default fallback, arbitrary connection string | `GetSapSystemBySID` is exact and fail-closed; login requires an explicit configured SID and never accepts a client connection string. The unused default-system fallback was removed. | Verified by unit tests |
| S5 | Arbitrary modal windows auto-confirmed | Removed dialog button pressing for login/export/security paths. Unknown modals return `user_action_required`; both the export format dialog and post-save dialog wait for user dismissal and fail closed on timeout. | Static verified; live SAP pending |
| S6 | Arbitrary export path, overwrite, and false success | Exports are confined to `exportRootDir`; traversal/absolute filenames/existing files are rejected; worker verifies a newly written file. | Verified by path tests; live SAP pending |
| S7 | Pipe token in argv, predictable fallback, weak pipe ACL | Token is passed through one inherited environment variable, generated with 32 random bytes, and fails closed. Pipe security attributes use a protected current-user/SYSTEM DACL descriptor and a contract test verifies `SE_DACL_PROTECTED`. | Verified by contract tests |
| S8 | Windows audit ACL inherited permissive access | Audit/log files receive a protected DACL for SYSTEM and owner; test reads back `SE_DACL_PROTECTED`. | Verified on Windows |
| S9 | `SAP_CONFIG_PATH` silently fell back | Explicit env path is exclusive; missing, malformed, or invalid config fails startup. | Verified by unit tests |
| C1 | `Response.Data` publication raced with `onFinal` | Finalization ordering and ownership changed; race suite passes. | Verified by `-race` |
| C2 | Timed-out or unhealthy workers remained reusable/pending | Foreground timeout retires the worker; heartbeat failure triggers bounded restart; pending writes remain unsafe and are never auto-resent. | Verified by unit/race tests; live SAP pending |
| C3 | Busy preflight leaked Pending/transition lease | All preflight rejection paths clear reservation and transition state atomically. | Verified by unit/race tests |
| C4 | Coordinator initialized COM | Removed coordinator `sapgui.Init`; COM remains worker-only. | Static verified |
| C5 | Async destroy could kill a replacement worker | Destroy is bound to worker PID and epoch instead of session key alone; invalid timestamps are ignored and stale epochs do not close a replacement. | Verified by unit/race tests |
| C6 | Background loops could restart workers after close | Added a closed barrier and joined the busy-poll loop and background worker lifecycle before `Server.Close` returns. | Verified by unit/race tests |
| C7 | Concurrent `StartWorker` could spawn duplicate workers | Per-key startup serialization prevents duplicate starts. | Verified by unit/race tests |
| C8 | Worker stdout/stderr buffer was unbounded | Replaced with fixed-capacity tail buffer. | Verified by unit tests |
| T1 | `send_command.busy_timeout` ignored and false success possible | Timeout is parsed and used; unavailable post-state returns pending/failure instead of success. | Verified by contract tests; live SAP pending |
| T2 | `press_button` fail-open checks and no post-state | Required checks fail closed; target must be a changeable `GuiButton`; post-state is validated. | Verified by contract tests; live SAP pending |
| T3 | `text.set` accepted arbitrary components and did not read back | Runtime type allowlist and readback verification added; `GuiPasswordField` is explicitly rejected before any write. | Verified by contract tests; live SAP pending |
| T4 | `table_write` truncated fractions and lacked bounds/readback | Strict integer parsing, bounds checks, numeric preservation, and readback verification added. | Verified by contract tests; live SAP pending |
| T5 | Debugger empty values and normalization false failures | Existence checks and type-aware comparison added. | Verified by contract tests; live SAP pending |
| T6 | Business failures returned `isError=false`; unsafe evidence could be stripped | Unified response error semantics; sanitizer preserves `unsafe_until_verified`, `retry_safe`, `action_result_unknown`, and `operation_state`. | Verified by response tests |
| T7 | `0:1` alias advertised but rejected by worker | Session normalization unified across coordinator and worker. | Verified by routing tests |
| T8 | Number arguments silently truncated | Integer schemas and strict conversion reject fractions, NaN, infinity, and out-of-range values. | Verified by schema/unit tests |
| T9 | Breakpoint verification failure could still report success | Pre-check failure stops dispatch; post-check failure returns an error. | Verified by contract tests; live SAP pending |
| T10 | Dangerous button/debugger actions lacked bound confirmation | Server-issued, single-use confirmation is bound to session/system/element/action and enforced for explicit `press_button`, grid row/toolbar button presses, tree item presses, F8 execution, and mutating debugger actions. Explicit button semantics cannot be safely classified from an element ID alone, so all explicit `press_button` calls are challenged; equivalent write paths now use the same confirmation helper. | Verified by confirmation tests |
| T11 | Partial topology registered as trusted sessions | Scanner sessions are ignored unless topology is complete; existing registry state is preserved. | Static verified; live SAP pending |
| T12 | Dangerous SAP commands lacked policy | `/n...`, `/i`, and `/$...` require explicit `confirm=true`; `/nend` and `/nex` are covered by `/n...`. | Verified by command tests |
| D1 | `responseTextMode`, `smartDispatch`, and trace config were stale | Removed unsupported config and synchronized docs/examples. | Verified by build/contract tests |
| D2 | Explicit zero log retention was overwritten | Key-presence flags preserve explicit `0`; omitted values still get defaults. | Verified by config tests |
| D3 | Log write errors were swallowed | Startup probes log targets and propagates open/ACL errors. | Verified by config/audit tests |
| D4 | Audit result files lacked retention and dropped `Content` | Content auditing is opt-in; external files include `Content` and are pruned by count/age. | Verified by audit tests |
| D5 | Tool count/session/debugger docs drifted | Registry contract test asserts 33 tools and conditional `session_id`; docs aligned. | Verified by registry tests |
| D6 | Repo guidance prohibited tests and Makefile did nothing | Guidance now requires tests; `make check` runs build/vet/test/race. | Verified by `make check` |
| D7 | Go version docs lagged `go.mod` | Docs and agent guidance now require Go 1.27.0+. | Verified by docs review |
| D8 | `force` schema and manual-login source drifted | `force` is exposed; immediate registration source is `configured_login`. | Verified by schema/code review |

## Executed gates

```text
go build ./...                         PASS
go vet ./...                           PASS
go test -count=1 ./...                 PASS
CGO_ENABLED=1 go test -race -count=1 ./...  PASS
make check                             PASS
```

Race execution used Go 1.27.4 windows/amd64 and MinGW-w64 GCC 16.2.0.

## Live SAP boundary

The following still require an isolated R1E read-only pilot before production use:

- configured login and post-login modal behavior
- button/text/table write readback and busy-state transitions
- export dialog flow and file creation through SAP GUI
- breakpoint/debugger state transitions
- complete-vs-partial topology behavior against real SAP sessions

No S4H write test was run. No production credential was used.

## Compatibility and rollback

Breaking safety defaults are intentional:

- `serverMode` defaults to `readonly`; write workflows require `serverMode: full`.
- `login_to_sap` accepts only an exact configured SID; passwords and connection strings are not MCP parameters.
- exports default to `exportRootDir` and never overwrite.
- unknown SAP GUI modals require user action.

Rollback tag: `rollback/cf8051d-review`.
