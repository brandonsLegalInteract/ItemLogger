# DevOps Manager CLI

A CLI for Azure DevOps designed to be invoked by AI agents and shell scripts as a programmatic interface — like `npm`, `gh`, or `az`. Wraps work item management (CRUD, linking, search, WIQL), wiki operations, attachments, and queries behind a single `devops` command.

Two implementations live side by side:

- **`devops-go/`** — Go port (active version). ~12 MB stripped binary, single executable, fast cold start, OAuth or PAT auth.
- **`Devops Manager/`** — original .NET 10 implementation, still maintained.

Both deploy as `devops.exe` on PATH; whichever was published last wins.

## Documentation for AI Tools

[devops_cli.md](devops_cli.md) — comprehensive command reference designed for AI agents to load as conversation context.

---

## Quick start (Go version)

### 1. Build & deploy

```bash
cd devops-go
publish.bat                 # builds, copies to %USERPROFILE%\.local\publish, adds to PATH
```

Or use the **Deploy Go Binary** JetBrains run configuration in `.idea/runConfigurations/`.

After the first deploy, restart your terminal so the new PATH is picked up.

### 2. Configure

On first run, the CLI auto-creates a config template at `%AppData%\devops\config.json`:

```json
{
  "organization": "your-org",
  "project": "Your Project",
  "personalAccessToken": "",
  "apiVersion": "7.1",
  "wikiProject": "optional-wiki-project",
  "wikiIdentifier": "optional-wiki-id"
}
```

Fill in `organization` and `project` (required). Auth is handled separately — see below.

### 3. Authenticate (pick one)

**Option A — OAuth (recommended).** Leave `personalAccessToken` blank. Sign in via any of:

```bash
az login                    # Azure CLI (most common)
azd auth login              # Azure Developer CLI
Connect-AzAccount           # Az PowerShell
```

`devops` will reuse your existing Microsoft session via `azidentity.DefaultAzureCredential`. No app registration, no portal trip, no PAT to rotate. Run `devops whoami` to confirm.

> **Note:** Visual Studio / VS Code login alone is **not** sufficient — Microsoft removed those from the default credential chain in 2023. Install Azure CLI and run `az login`.

**Option B — Personal Access Token.** Set `personalAccessToken` in the config file, or set the `DEVOPS_PAT` environment variable. PAT scopes needed: Work Items (Read/Write), Wiki (Read/Write).

### 4. Verify

```bash
devops whoami
# auth mode: oauth
# user:      Your Name
# account:   you@yourcompany.com
```

---

## Command reference

Run `devops --help` or `devops <command> --help` for full syntax.

### Work items

```bash
# List by type
devops list bug --top 10
devops list bug --after 2025-01-01 --before 2025-02-01
devops list "User Story"          # spaces work; user-story / userStory also work

# Get a single item with all fields & relations
devops get 42

# Create
devops create bug --title "Login fails" --severity high --priority 1
devops create feature --title "OAuth support" --desc "Add OIDC..."
devops create user-story --title "As a user..." --state "Ready for Dev"

# Update
devops update bug 42 --title "New title" --severity critical
devops update feature 100 --priority 2

# Change state
devops state 42 active
devops state 42 "Code Review"

# Hierarchy
devops link 10 42                 # 42 becomes a child of 10
devops children 10

# Assignment
devops assign 42 --user "you@company.com"
devops unassign 42
```

### Search & queries

```bash
# Title search
devops search "login"
devops search "crash" --top 50

# Tag search (whole-word match)
devops search --tag regression
devops search "login" --tag triage      # AND combined

# Raw WIQL
devops query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'"

# Saved queries (stored in %AppData%\devops\queries.json)
devops query save my-bugs --wiql "SELECT [System.Id] FROM WorkItems WHERE [System.WorkItemType]='Bug' AND [System.AssignedTo]=@me"
devops query run my-bugs --top 20
devops query list
devops query delete my-bugs

# Azure DevOps shared queries
devops query shared
devops query shared-run <query-guid>

# Legacy form: type + state
devops query bug --state active --top 5
```

### Comments

```bash
devops comment get 42
devops comment add 42 --text "Fixed in build 42.1"
```

### Attachments

```bash
devops attachment list 42                                    # list all on a WI
devops attachment info 42                                    # adds MIME type, size, AI-processability flags
devops attachment info 42 <attachment-id>                    # one specific attachment
devops attachment upload ./screenshot.png --to 42 --comment "Repro"
devops attachment get <attachment-id> --output ./out.pdf
devops attachment link 42 <attachment-url>
```

### Field discovery

```bash
devops fields types                # list every WI type in the project
devops fields states bug           # valid states (highlights creation-valid ones)
devops fields rules feature        # creation-time rules (Process API, default)
devops fields rules feature --wit  # WIT API runtime view (may 404 on some tenants)
devops fields bug                  # required fields with allowed values
devops fields bug --all            # all fields, not just required
```

### Wiki

```bash
devops wiki list
devops wiki pages /Architecture --depth 100
devops wiki get /Architecture/Overview

devops wiki search "deployment"          # ALM Search API (server-side)
devops wiki grep "deployment"            # local download + grep, results include line numbers
devops wiki tree                         # full tree, cached 12h
devops wiki tree --refresh               # force refresh

devops wiki create /Wiki/NewPage --content "# Heading\nBody"
devops wiki create /Wiki/NewPage --file ./content.md --comment "Initial draft"
devops wiki delete /Wiki/OldPage
```

### Users / identity

```bash
devops users        # project team members
devops team         # users with assigned work items (WIQL GROUP BY)
devops whoami       # show authenticated identity and auth mode
```

### Type / state name normalization

These all resolve to the same value:

| Input | Becomes |
|---|---|
| `user-story`, `userStory`, `UserStory`, `"User Story"` | `User Story` |
| `in-progress`, `inProgress`, `"In Progress"` | `In Progress` |
| `awsondev` | `AWS (on Dev)` |
| `qapassed` | `QA Passed` |

Run `devops fields types` and `devops fields states <type>` to discover what's valid in your project.

---

## Configuration

| Path | What |
|---|---|
| `%AppData%\devops\config.json` | Org / project / PAT / wiki settings |
| `%AppData%\devops\queries.json` | Locally saved WIQL queries |
| `%LocalAppData%\DevopsManager\cache\` | Wiki tree cache (12-hour TTL) |

Override config path with `--config <path>` on any command.

### Environment variables

- `DEVOPS_PAT` — overrides `personalAccessToken` from the config file. Takes precedence over OAuth.
- `AZURE_TENANT_ID` / `AZURE_CLIENT_ID` / `AZURE_CLIENT_SECRET` — used by `azidentity` for service principal auth (CI scenarios).

### Auth resolution order

1. `DEVOPS_PAT` env var → PAT (Basic auth)
2. `personalAccessToken` in config → PAT
3. Otherwise → OAuth via `azidentity.DefaultAzureCredential` (chain: env vars → workload identity → managed identity → az CLI → azd → Az PowerShell)

---

## Architecture

### Go version (`devops-go/`)

```
devops-go/
├── main.go
├── publish.bat                       # build + deploy + PATH update
├── cmd/                              # cobra command definitions (one file per group)
│   ├── root.go
│   ├── list.go / get.go / create.go / update.go / state.go
│   ├── link.go / children.go / search.go / comment.go / assign.go
│   ├── query.go / attachment.go / fields.go / wiki.go
│   ├── users.go / whoami.go
└── internal/
    ├── config/    config.go           # JSON load + auto-template
    ├── auth/      auth.go             # PAT (Basic) or OAuth (Bearer via azidentity)
    ├── normalize/ normalize.go        # type/state name flexibility
    └── devops/                        # service layer
        ├── service.go                 # HTTP client, helpers, ParsePriority/Severity
        ├── workitems.go               # CRUD + WIQL helpers
        ├── queries.go                 # WIQL + local query store
        ├── users.go                   # users / team / whoami probe
        ├── attachments.go             # upload / download / metadata / AI-processability
        └── wiki.go                    # pages / grep / tree + cache
```

**Dependencies:** `cobra` (CLI), `azidentity`/`azcore` (OAuth). HTTP and JSON come from the standard library.

**Patterns:** auth provider interface (`PATProvider` / `OAuthProvider`), JSON Patch for work item mutations, parallel batched goroutines for wiki tree traversal, in-memory token cache for the process lifetime.

### .NET version (`Devops Manager/`)

Original implementation. .NET 10, RestSharp, Newtonsoft.Json, async/await throughout, PAT via .NET User Secrets. See `Devops Manager/` for source.

---

## Troubleshooting

**`command not found: devops` after first deploy** — `setx` doesn't update already-running shells. Open a fresh terminal.

**`failed to acquire OAuth token: AzureCLICredential: executable not found on path`** — Install Azure CLI (`winget install Microsoft.AzureCLI`) and run `az login`. Or set `DEVOPS_PAT` to use a PAT instead.

**`401 Unauthorized` (PAT mode)** — PAT expired, revoked, or lacks the required scopes. Generate a new one with Work Items + Wiki read/write.

**`'organization' and 'project' must be set`** — The auto-created config template has empty values. Edit `%AppData%\devops\config.json` and fill them in.

**Wiki commands fail** — Verify `wikiProject` and `wikiIdentifier` in config. Try `devops wiki list` to see what's discoverable.

**Stale wiki search results** — Pass `--refresh` to bypass the 12-hour cache: `devops wiki grep "term" --refresh`.

---

## .NET legacy install (if you need it)

```bash
cd "Devops Manager"
dotnet restore
dotnet user-secrets set "DevopsConfig:PersonalAccessToken" "<your-pat>"
publish.bat                                  # publishes to %USERPROFILE%\.local\publish
```

PAT-only (no OAuth support in this version). Edit `appsettings.json` for org/project/wiki settings.

---

## Contributing

1. Fork the repo
2. Branch: `git checkout -b feature/my-thing`
3. Commit, push, open a PR

For Go changes, run `go build ./...` and `go vet ./...` from `devops-go/` before pushing.
