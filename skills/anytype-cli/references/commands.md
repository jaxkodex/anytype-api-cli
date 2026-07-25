# anytype-api command reference

Every command accepts the global flags:

| Flag       | Default | Description                                   |
| ---------- | ------- | --------------------------------------------- |
| `--format` | `toon`  | Output format: `toon`, `table`, or `json`     |
| `--full`   | `false` | Show complete field values without truncation |

Environment: `ANYTYPE_API_KEY` (required, bearer token), `ANYTYPE_API_URL`
(optional, default `http://127.0.0.1:31009`). The CLI sends the required
`Anytype-Version` header automatically.

## Contents

- [auth](#auth) — obtain an API key
- [search](#search) — global search across all spaces
- [spaces](#spaces) — list/get/create/update workspaces
- [types](#types) — object types in a space
- [objects](#objects) — pages, notes, tasks, …
- [properties](#properties) — schema properties in a space
- [tags](#tags) — select/multi-select values on a property
- [files](#files) — upload/download/delete files
- [lists](#lists) — collections and sets

## auth

Two-step flow against the local Anytype app; does not itself need an API key.

```sh
anytype-api auth challenge --app my-agent
# → prints challenge_id; the Anytype app shows a 4-digit code

anytype-api auth api-key --challenge <challenge_id> --code <code> --format json
# → { "api_key": "..." }; export as ANYTYPE_API_KEY
```

| Command     | Flags                                                                  |
| ----------- | ---------------------------------------------------------------------- |
| `challenge` | `--app` (app name shown to the user, default `anytype-api-cli`)        |
| `api-key`   | `--challenge` (required), `--code` (required, 4-digit code from app)   |

## search

`anytype-api search [query]` — matches object names and snippets across every
space.

| Flag       | Short | Default | Description                                          |
| ---------- | ----- | ------- | ---------------------------------------------------- |
| `--type`   | `-t`  | —       | Object type to include, repeatable (`page`, `task`…) |
| `--limit`  | `-L`  | `100`   | Max results (max 1000)                               |
| `--offset` |       | `0`     | Results to skip (pagination)                         |

File-layout objects (`file`, `image`, `video`, `audio`, `pdf`) are excluded
by default; pass the matching `--type` to include them.

```sh
anytype-api search roadmap
anytype-api search "launch" --type task --type page --limit 10
anytype-api search roadmap --format json | jq '.data[].id'
```

## spaces

Bare `anytype-api spaces` lists spaces. Subcommands: `list`, `get <id>`,
`create`, `update <id>`.

| Flag            | Applies to       | Description                                        |
| --------------- | ---------------- | -------------------------------------------------- |
| `--fields`      | `list`           | Columns, default `name,network,id`; also `description`, `gateway` |
| `--limit`/`--offset` | `list`      | Pagination (default 100, max 1000)                 |
| `--name`        | `create`,`update`| Space name (required to create)                    |
| `--description` | `create`,`update`| Space description                                  |
| `--file` `-f`   | `create`,`update`| JSON payload, `-` for stdin; flags override fields |

```sh
anytype-api spaces list --fields name,description,id
anytype-api spaces create --name "Research" --description "Papers and notes"
anytype-api spaces update <space-id> --name "Renamed"
```

## types

All subcommands require `--space` (`-s`). Subcommands: `list`, `get <id>`,
`create`, `update <id>`, `delete <id>`.

| Flag       | Applies to        | Description                                       |
| ---------- | ----------------- | ------------------------------------------------- |
| `--space`  | all (required)    | Space id                                          |
| `--limit`/`--offset` | `list`  | Pagination                                        |
| `--file` `-f` | `create`,`update` | JSON payload (`CreateTypeRequest` shape), `-` = stdin |
| `--name`   | `create`,`update` | Type name                                         |
| `--plural` | `create`,`update` | Plural name                                       |
| `--key`    | `create`,`update` | Type key, snake_case                              |
| `--layout` | `create`,`update` | `basic`, `note`, `profile`, `action`              |
| `--icon`   | `create`,`update` | Emoji icon                                        |
| `--yes` `-y` | `delete`        | Skip confirmation prompt                          |

`delete` archives the type. `list` output includes each type's **key** —
that is what `objects create --type-key` expects.

```sh
anytype-api types list --space <space-id>
anytype-api types create --space <space-id> --name Task --plural Tasks --layout basic --icon ✅
```

## objects

All subcommands require `--space` (`-s`). Subcommands: `list`, `get <id>`,
`create`, `update <id>`, `delete <id>`.

| Flag         | Applies to        | Description                                  |
| ------------ | ----------------- | -------------------------------------------- |
| `--space`    | all (required)    | Space id                                     |
| `--limit`/`--offset` | `list`    | Pagination                                   |
| `--file` `-f`| `create`,`update` | JSON payload, `-` for stdin                  |
| `--type-key` | `create`,`update` | Type key (`page`, `task`, …) — required info to create |
| `--name`     | `create`,`update` | Object name                                  |
| `--icon`     | `create`,`update` | Emoji icon                                   |
| `--body`     | `create`,`update` | Markdown body                                |
| `--yes` `-y` | `delete`          | Skip confirmation prompt                     |

`update` is partial — only supplied fields change. `delete` archives.
Use `get --full` (or `--format json`) to read a complete Markdown body.

```sh
anytype-api objects create --space <space-id> --type-key page \
  --name "Meeting notes" --body "# Agenda\n- item"
anytype-api objects get <object-id> --space <space-id> --format json
anytype-api objects delete <object-id> --space <space-id> --yes
```

### JSON payload shape (`--file`)

Setting property values (Status, Priority, Due date, …) requires a JSON
payload — there are no convenience flags for them. The payload follows the
API's `CreateObjectRequest`: optional `name`, `body`, `icon`, `template_id`,
required `type_key`, and a `properties` array. Each entry names the property
by its snake_case **key** (not its id — get keys from `properties list` or
from the type's definition) plus one value field matching the property's
format:

| Property format  | Value field                                              |
| ---------------- | -------------------------------------------------------- |
| `text` / `url` / `email` / `phone` | `"text"` / `"url"` / `"email"` / `"phone"`: string |
| `number`         | `"number"`: number                                       |
| `select`         | `"select"`: one tag, by tag **key or id**                |
| `multi_select`   | `"multi_select"`: array of tag keys/ids                  |
| `date`           | `"date"`: ISO-8601 string                                |
| `checkbox`       | `"checkbox"`: boolean                                    |
| `files` / `objects` | `"files"` / `"objects"`: array of ids                 |

```sh
anytype-api objects create --space <space-id> --format json --file - <<'EOF'
{
  "type_key": "task",
  "name": "Ship v1.2",
  "properties": [
    { "key": "priority", "select": "urgent" },
    { "key": "due_date", "date": "2026-08-01" },
    { "key": "done", "checkbox": false }
  ]
}
EOF
```

The same `properties` shape works with `objects update --file`.

## properties

All subcommands require `--space` (`-s`). Subcommands: `list`, `get <id>`,
`create`, `update <id>`, `delete <id>`.

| Flag        | Applies to        | Description                                   |
| ----------- | ----------------- | --------------------------------------------- |
| `--space`   | all (required)    | Space id                                      |
| `--limit`/`--offset` | `list`   | Pagination                                    |
| `--file` `-f` | `create`,`update` | JSON payload, `-` for stdin                 |
| `--name`    | `create`,`update` | Property name (required to create)            |
| `--format`  | `create`          | One of `text`, `number`, `select`, `multi_select`, `date`, `files`, `checkbox`, `url`, `email`, `phone`, `objects` (required to create) |
| `--key`     | `create`,`update` | snake_case key                                |
| `--yes` `-y`| `delete`          | Skip confirmation prompt                      |

Note: on `properties create`, `--format` means the *property format*, not the
output format (the create command prints its result in toon).

```sh
anytype-api properties create --space <space-id> --name "Due date" --format date
```

## tags

Tags are the values of a `select`/`multi_select` property. All subcommands
require `--space` (`-s`) **and** `--property` (`-p`). Subcommands: `list`,
`get <id>`, `create`, `update <id>`, `delete <id>`.

| Flag         | Applies to        | Description                                 |
| ------------ | ----------------- | -------------------------------------------- |
| `--space`    | all (required)    | Space id                                     |
| `--property` | all (required)    | Property id the tags belong to               |
| `--file` `-f`| `create`,`update` | JSON payload, `-` for stdin                  |
| `--name`     | `create`,`update` | Tag name (required to create)                |
| `--color`    | `create`,`update` | `grey`, `yellow`, `orange`, `red`, `pink`, `purple`, `blue`, `ice`, `teal`, `lime` |
| `--key`      | `create`,`update` | Optional custom key                          |
| `--yes` `-y` | `delete`          | Skip confirmation prompt                     |

```sh
anytype-api tags create --space <space-id> --property <property-id> --name Urgent --color red
```

## files

All subcommands require `--space` (`-s`). Subcommands: `upload <path>`,
`download <file-id>`, `delete <file-id>`.

| Flag         | Applies to | Description                                        |
| ------------ | ---------- | --------------------------------------------------- |
| `--space`    | all (req.) | Space id                                            |
| `--output` `-o` | `download` | Destination path, `-` for stdout                 |
| `--skip-bin` | `delete`   | Permanently delete instead of moving to bin ⚠️      |
| `--yes` `-y` | `delete`   | Skip confirmation prompt                            |

`download` without `--output` streams to stdout when piped, otherwise writes
`<file-id>.<ext>` inferred from the media type. To find file ids, search with
`--type file` (or `image`, `video`, `audio`, `pdf`).

```sh
anytype-api files upload ./photo.png --space <space-id> --format json
anytype-api files download <file-id> --space <space-id> --output photo.png
```

## lists

Collections and sets. All subcommands require `--space` (`-s`). Subcommands:
`views <list-id>`, `objects <list-id>`, `add <list-id> <object-id>...`,
`remove <list-id> <object-id>`.

| Flag       | Applies to           | Description                                |
| ---------- | -------------------- | ------------------------------------------- |
| `--space`  | all (required)       | Space id                                    |
| `--view`   | `objects` (required) | View id to filter/sort by (from `views`)    |
| `--limit`/`--offset` | `views`,`objects` | Pagination                          |
| `--yes` `-y` | `remove`           | Skip confirmation prompt                    |

Only **collections** can be modified with `add`/`remove`; a set's membership
comes from its query. Find list ids with
`anytype-api search --type collection --type set`.

```sh
anytype-api lists views <list-id> --space <space-id>
anytype-api lists objects <list-id> --space <space-id> --view <view-id>
anytype-api lists add <list-id> <object-id-1> <object-id-2> --space <space-id>
anytype-api lists remove <list-id> <object-id> --space <space-id> --yes
```
