# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Purpose

This is a CLI tool (`devops`) designed to be invoked by AI agents as a programmatic interface to Azure DevOps — similar to how agents use `npm`, `python`, or `dotnet` commands. The CLI exposes work item management, wiki operations, attachments, and queries as simple shell commands.

## Build & Run Commands

All commands run from the `Devops Manager/` directory:

```bash
dotnet restore                        # Restore NuGet dependencies
dotnet build                          # Build (Debug)
dotnet build -c Release               # Build (Release)
dotnet run -- <command> [args]        # Run a CLI command
dotnet publish -c Release             # Publish standalone executable
```

The compiled executable is named `devops` (assembly name). No test project exists.

## Architecture

**Layered console application** (.NET 10.0, C#) with six source files:

- **Program.cs** — CLI entry point. Parses arguments, routes to command handlers (`HandleList`, `HandleGet`, `HandleCreate`, etc.), and implements the `--help` system. All command definitions and argument parsing live here.
- **devopsService.cs** — Core service layer. Wraps the Azure DevOps REST API using RestSharp with PAT-based Basic Auth. Handles work items (CRUD, linking, search, WIQL), comments, attachments (upload/download/MIME detection), wiki operations (recursive tree traversal, content grep, caching), and user/team queries. Uses `async/await` throughout with `Task.WhenAll` for batch parallel calls.
- **DevopsConfig.cs** — Configuration POCO bound from `appsettings.json` and user secrets. Holds organization, project, PAT, API version, and wiki identifiers.
- **Enums.cs** — `WorkItemType`, `WorkItemState`, `BugSeverity`, `Priority` enums with `ToApiString()` extension methods for API-compatible string conversion.
- **JsonHelper.cs** — Thin wrappers around `Newtonsoft.Json` for serialize/deserialize/parse.
- **QueryConfig.cs** — Manages local persistence of saved WIQL queries (load/save/delete from a JSON file).

**Data flow:** `Program.cs` (parse args) → `DevopsService` (API calls via RestSharp) → Azure DevOps REST API (`{org}.visualstudio.com`).

## Key CLI Command Groups

| Command | Example | Purpose |
|---------|---------|---------|
| `list <type>` | `list feature --top 10` | List work items by type |
| `get <id>` | `get 42` | Get work item details |
| `create <type>` | `create bug --title "..." --severity high` | Create work item |
| `update <type> <id>` | `update bug 42 --title "..."` | Update work item |
| `state <id> <state>` | `state 42 active` | Change work item state |
| `link <parent> <child>` | `link 10 42` | Create parent-child link |
| `search <keyword>` | `search "login"` | Search by title |
| `query run <name>` | `query run my-bugs` | Execute saved WIQL query |
| `query wiql <wiql>` | `query wiql "SELECT ..."` | Run raw WIQL |
| `attachment upload` | `attachment upload 42 ./file.pdf` | Upload and link attachment |
| `wiki get <path>` | `wiki get /Architecture` | Get wiki page content |
| `wiki grep <term>` | `wiki grep "deployment"` | Search wiki content locally |

Run `dotnet run -- help` or `dotnet run -- help <command>` for full usage.

## Dependencies

- **RestSharp** (v113.1.0) — HTTP client for Azure DevOps API
- **Newtonsoft.Json** (v13.0.4) — JSON handling
- **Microsoft.Extensions.Configuration + UserSecrets** (v10.0.2) — Config binding from `appsettings.json` and user secrets

## Configuration

`appsettings.json` holds non-secret connection settings (`Organization`, `Project`, `ApiVersion`, `WikiProject`, `WikiIdentifier`).

The **Personal Access Token** (PAT) is stored in the .NET User Secrets store (not in source). To manage it:

```bash
dotnet user-secrets set "DevopsConfig:PersonalAccessToken" "<your-pat>"   # Set/update
dotnet user-secrets list                                                   # View stored secrets
```

User secrets override `appsettings.json` values at runtime. The PAT is used for HTTP Basic Auth against the Azure DevOps REST API.

## Caching

Wiki page trees are cached locally at `%LOCALAPPDATA%\DevopsManager\cache\` with a 12-hour TTL. Use the `--refresh` flag to force a fresh fetch.

## Code Conventions

- Nullable reference types enabled (`<Nullable>enable</Nullable>`)
- Implicit usings enabled
- Async/await for all API operations
- JSON Patch (`application/json-patch+json`) for work item updates
- `ConcurrentBag<T>` for thread-safe collection in parallel operations
- Modern C# patterns: switch expressions, string interpolation, extension methods
