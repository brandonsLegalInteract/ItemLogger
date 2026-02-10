---
description: How to use the DevOps Manager CLI tool to manage work items, queries, and attachments.
---
# DevOps Manager CLI

This workflow describes the capabilities and usage of the `devops` CLI tool.
The tool allows you to manage Azure DevOps work items directly from the command line.

## Core Commands

### List Work Items

List work items by type (feature, bug, task, etc.).

```bash
devops list feature --top 10
devops list bug --state active
```

### Get Work Item Details

Retrieve a specific work item by ID.

```bash
devops get 1234
```

### Search

Search for work items by keyword.

```bash
devops search "login page" --top 5
```

### Create Work Items

Create new work items.

```bash
devops create feature --title "New Feature" --desc "Description of the feature"
devops create bug --title "Critical Crash" --severity critical --priority 1
```

### Update Work Items

Update existing work items.

```bash
devops update bug 1234 --state resolved --severity high
devops assign 1234 --user "John Doe"
devops comment add 1234 --text "Fixed in build 1.2.3"
```

## Advanced Features

### Queries

Run saved or shared queries.

```bash
# List saved queries
devops query list

# Run a saved query
devops query run my-query

# Run a shared Azure DevOps query
devops query shared-run [query-id]

# Run raw WIQL
devops query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'"

# Query by type and state
devops query feature --state active --top 5
```

### Attachments

Manage file attachments.

```bash
# List attachments
devops attachment list 1234

# Download attachment
devops attachment get [attachment-id] --output ./file.ext

# Upload attachment
devops attachment upload ./screenshot.png --to 1234

# Link uploaded attachment
devops attachment link 1234 "https://example.com/file.png"
```

### Wiki

Manage wiki pages and search content.

```bash
# List all wikis
devops wiki list

# Get specific page content
devops wiki get "/Wiki/Legal Interact/General Wiki"

# Search for pages using Azure DevOps Search API
devops wiki search "timesheet" --top 10

# Show full wiki tree structure (cached for 12 hours)
devops wiki tree

# Force refresh cache
devops wiki tree --refresh

# Search within page content
devops wiki grep "expenses" "/Wiki/Product" --max 20

# Create or update a wiki page
devops wiki create "New Page" --content "Page content" --comment "Initial commit"

# Delete a wiki page
devops wiki delete "Old Page" --comment "Removing outdated content"
```

> [!NOTE]
> The `wiki tree` command caches results for 12 hours to improve performance. Use `--refresh` to force a cache update.

## Quick Reference

**Types**: feature, bug, epic, implementation, issue, servicerequest, task, testcase, testplan, testsuite, userstory
**States**: new, active, resolved, closed, removed, requirementsgathering, devapproved, readyfordev, devinprogress, qainprogress, etc.
