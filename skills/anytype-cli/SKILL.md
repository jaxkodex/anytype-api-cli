---
name: anytype-cli
description: >-
  Drive a local Anytype workspace from the command line with the anytype-api
  CLI. Use this skill whenever the user wants to search, read, create, update,
  organize or delete anything in Anytype — spaces, objects (pages, notes,
  tasks), types, properties, tags, files, or lists/collections — or asks to
  "add this to Anytype", "find my note about X", "sync data into my
  workspace", or to script/automate Anytype. Also use it to authenticate
  against the local Anytype app (obtain an API key).
license: MIT
compatibility: >-
  Requires the anytype-api binary (Go 1.24+ to build from source) and a
  running Anytype desktop app exposing its local API on 127.0.0.1:31009.
---

# Anytype CLI

`anytype-api` is a command-line client for the local Anytype API. It is
designed for agents: the default output format (TOON) is token-efficient,
list output includes a `count: N of M total` line, and a `help[]:` block
suggests likely next commands.

## Setup checklist

1. **Binary**: check `anytype-api --version` (or `./anytype-api` if built
   locally). Build from the repo root with
   `go build -o anytype-api ./cmd/anytype-api` if missing.
2. **Anytype app**: the Anytype desktop app must be running on the same
   machine; it serves the API at `http://127.0.0.1:31009`. Override with
   `ANYTYPE_API_URL` if it lives elsewhere.
3. **API key**: every command except `auth` needs `ANYTYPE_API_KEY` exported.
   If it is missing, run the auth flow below.

### Authentication flow (one-time)

Authentication is interactive — the human must read a 4-digit code off the
Anytype desktop app, so ask them for it:

```sh
anytype-api auth challenge --app my-agent   # prints a challenge_id; app shows a 4-digit code
anytype-api auth api-key --challenge <challenge_id> --code <4-digit-code> --format json
export ANYTYPE_API_KEY=<api_key from the response>
```

## Core concepts

- **Space**: a workspace. Almost every command needs `--space <space-id>`;
  get ids from `anytype-api spaces list`.
- **Object**: a page/note/task/etc. inside a space. Objects have a **type**
  (referenced by snake_case *type key* like `page`, `task`) and a Markdown
  body.
- **Type / Property / Tag**: schema. Properties belong to a space; tags are
  the selectable values of a `select`/`multi_select` property and need both
  `--space` and `--property`.
- **List**: a collection or set. Only collections accept `add`/`remove`;
  a set's members come from its query. Find list ids via
  `anytype-api search --type collection --type set`.

## Standard workflow

Resolve ids before acting — never guess them:

```sh
anytype-api spaces list                          # → space id
anytype-api types list --space <space-id>        # → type keys for --type-key
anytype-api search "meeting notes" --type page   # → object ids, across all spaces
anytype-api objects get <object-id> --space <space-id> --full
```

Create and update:

```sh
anytype-api objects create --space <space-id> --type-key page \
  --name "Weekly review" --icon 📝 --body "$(cat notes.md)"

anytype-api objects update <object-id> --space <space-id> --name "New name"
```

For complex payloads — including setting property values like Status or Due
date, which have no convenience flags — pass JSON via `--file` (`-` = stdin);
the payload shape is documented in
[references/commands.md](references/commands.md). Flags override fields in
the file, so a file can serve as a template. Updates are partial: only
supplied fields change.

`search` is cross-space: when resolving something by name, check the space id
on each hit, and if several results match, confirm the right one with the
user rather than picking arbitrarily.

## Output formats

Every command takes `--format toon|table|json` and `--full`.

- **toon** (default): keep it when you (the agent) are the reader — it is
  ~40% cheaper in tokens than JSON. Long values are truncated unless you pass
  `--full`.
- **json**: use when piping to `jq` or when you need every field or exact,
  untruncated values. Toon truncates values past 200 characters — ids fit
  comfortably, but bodies and descriptions get cut (the output then hints to
  re-run with `--full`).
- **table**: only for output shown directly to a human in a terminal.

## Non-interactive / scripting rules

- `delete` commands prompt for confirmation; pass `--yes` (`-y`) when running
  without a TTY, but only after confirming the delete is really wanted.
  Deletes of objects/types/properties **archive** rather than destroy;
  `files delete --skip-bin` is the one permanent delete — avoid it unless
  explicitly requested.
- Lists paginate with `--limit` (default 100, max 1000) and `--offset`. Check
  the `count: N of M total` line and page through when M > N.
- Errors go to stderr with a non-zero exit code; a `401` means
  `ANYTYPE_API_KEY` is missing/stale (re-run the auth flow), and a connection
  refused means the Anytype app isn't running.

## Full command reference

For the complete list of subcommands, flags, defaults, and per-command
examples (spaces, objects, types, properties, tags, files, lists, search,
auth), read [references/commands.md](references/commands.md). When unsure
about a flag, `anytype-api <cmd> <sub> --help` is authoritative.
