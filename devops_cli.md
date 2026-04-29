---
description: How to use the DevOps Manager CLI tool to manage work items, queries, attachments, and wiki content from Azure DevOps.
---
# DevOps Manager CLI

This workflow describes the capabilities and usage of the `devops` CLI tool.
The tool allows you to manage Azure DevOps work items, wiki, queries, and
attachments directly from the command line.

All output is JSON unless stated otherwise. Pipe through `jq` or `head` for
large results to keep context lean.

## Auth

Authentication is automatic. The CLI uses (in order): `DEVOPS_PAT` env var,
`personalAccessToken` from config, or OAuth via `azidentity` (reuses an active
`az login` / `azd auth login` / `Connect-AzAccount` session). Run
`devops whoami` to confirm identity and mode.

## Core Commands

### List Work Items

List work items by type, optionally filtered by date range.

```bash
devops list feature --top 10
devops list bug --after 2025-01-01
devops list bug --after 2025-01-01 --before 2025-02-01
devops list "User Story"        # spaces, hyphens, and camelCase all work
```

State filtering goes through `query` (see below), not `list`.

### Get Work Item Details

Retrieve a specific work item by ID with all fields and relations.

```bash
devops get 1234
```

### Search

Search work items by title keyword, by tag, or both (combined with AND).

```bash
devops search "login page" --top 5
devops search --tag regression
devops search "crash" --tag triage
```

### Create Work Items — IMPORTANT: Two-Step Process

**Always call `fields rules <type>` BEFORE `create`** to discover what's
required and what conditional constraints apply. This is the same pattern
TeamDevBot uses — the rules tell you which fields are mandatory, what allowed
values exist, and what conditional rules will fire (e.g., "Custom.FixType
becomes required when System.State = 'AWS (on Prod)'").

```bash
# Step 1: Discover what's required
devops fields rules bug                    # Process API ruleset (default)
devops fields <type>                       # required fields with allowed values
devops fields states <type>                # valid initial states (validForCreation: true)

# Step 2: Create with all required fields populated
devops create feature --title "OAuth support" --desc "Add OIDC..."
devops create bug --title "Login crash" --severity critical --priority 1
devops create "User Story" --title "As a user..." --state "Ready for Dev"

# Custom or any-other field (Custom.FixType, area paths, acceptance criteria,
# iteration, anything surfaced by `fields rules`):
devops create bug --title "..." \
  --field Custom.FixType=Hotfix \
  --field Microsoft.VSTS.Common.AcceptanceCriteria="Given... When... Then..."

# For many fields at once, use a JSON file:
devops create "User Story" --title "..." --fields-file ./story.json
# story.json:
# {
#   "System.AreaPath": "Project\\Team A",
#   "System.IterationPath": "Project\\Sprint 42",
#   "Custom.FixType": "Hotfix"
# }
```

`--field` and `--fields-file` work for any reference name discovered through
`fields rules` or `fields <type>`. **No need to write PowerShell wrappers** —
the CLI handles arbitrary fields directly.

If a `create` call fails with a validation error from Azure DevOps, re-fetch
the rules — there may be a conditional rule the prior context didn't surface.

### Update Work Items

Update existing work items. Same field rules apply — call `fields rules` if
you're changing state, since some transitions require additional fields.

```bash
devops update bug 1234 --state resolved --severity high
devops update bug 1234 --field Custom.FixType=Hotfix
devops update "User Story" 1234 --fields-file ./updates.json
devops state 1234 active                    # state-only shortcut
devops assign 1234 --user "user@company.com"
devops unassign 1234
devops comment add 1234 --text "Fixed in build 1.2.3"
devops comment get 1234
```

### Hierarchy

```bash
devops link 10 1234                         # 1234 becomes a child of 10
devops children 10
```

## Field & Rule Discovery

```bash
devops fields types                         # every work item type in the project
devops fields bug                           # required fields + allowed values
devops fields bug --all                     # all fields, not just required
devops fields states bug                    # valid states; validForCreation flag
devops fields rules bug                     # creation-time rules (Process API, default)
devops fields rules bug --wit               # WIT API runtime view (may 404 on some tenants)
```

The `rules` Process API output contains an array of rules with:
- `conditions`: when the rule fires (`when`, `whenNot`, `whenChanged`, `whenWas`)
- `actions`: what it does (`makeRequired`, `disallowValue`, `setValue`, etc.)

Read these before constructing a `create` call to avoid validation rejections.

## Advanced Features

### Queries

Run saved, shared, or raw WIQL queries.

```bash
devops query list                           # locally saved queries
devops query run my-query
devops query save my-bugs --wiql "SELECT [System.Id] FROM WorkItems WHERE [System.AssignedTo]=@me AND [System.WorkItemType]='Bug'"
devops query delete my-bugs

devops query shared                         # Azure DevOps shared queries (folder listing)
devops query shared-run <query-guid>

devops query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'"

# Legacy form: type + state
devops query feature --state active --top 5
```

### Attachments

```bash
devops attachment list 1234                 # list all on a work item
devops attachment info 1234                 # adds MIME type, size, AI-processability flags
devops attachment upload ./screenshot.png --to 1234 --comment "Repro"
devops attachment get <attachment-id> --output ./file.ext
devops attachment link 1234 <attachment-url>
```

### Wiki

```bash
devops wiki list                            # list all wikis in project
devops wiki get "/Wiki/Architecture/Overview"
devops wiki search "timesheet" --top 10     # ALM Search API (server-side)
devops wiki tree                            # full structure, cached 12h
devops wiki tree --refresh                  # force cache refresh
devops wiki grep "expenses" "/Wiki/Product" --max 20   # local download + grep
devops wiki create "/Wiki/NewPage" --content "# Heading" --comment "Initial"
devops wiki create "/Wiki/NewPage" --file ./page.md
devops wiki delete "/Wiki/OldPage"
```

> [!NOTE]
> `wiki tree` and `wiki grep` cache results for 12 hours. Pass `--refresh`
> to force a fresh fetch.

### Identity

```bash
devops whoami                               # auth mode + authenticated user
devops users                                # project team members
devops team                                 # users with assigned work items
```

## Quick Reference

**Types** (canonical forms; the CLI normalizes `user-story`, `userStory`, `"User Story"` to the same value):
feature, bug, epic, implementation, issue, "Service Request", task, "Test Case", "Test Plan", "Test Suite", "User Story"

**States** (project-specific — run `fields states <type>` to discover): new, active, resolved, closed, removed, "Requirements Gathering", "Dev Approved", "Ready for Dev", "Dev In Progress", "QA In Progress", "AWS (on Dev)", "AWS (on UAT)", "AWS (on Prod)", etc.

**Priority**: 1, 2, 3, 4
**Severity** (bugs only): critical, high, medium, low

## Common Workflow: Investigate a Bug

```bash
devops get 1234                             # full detail
devops attachment list 1234                 # any screenshots/files?
devops comment get 1234                     # discussion history
devops children 1234                        # related work items
```

## Common Workflow: Create a Bug Correctly

```bash
devops fields rules bug                     # what conditional fields apply?
devops fields bug                           # what's required out of the gate?
devops fields states bug                    # what initial state is valid?
devops create bug --title "..." --severity high --priority 2 --repro "Step 1..."
```
