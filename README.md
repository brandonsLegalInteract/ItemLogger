# DevOps Manager CLI

A .NET CLI tool that provides AI agents with programmatic access to Azure DevOps. Exposes work item management (CRUD, linking, search, WIQL), wiki operations (tree traversal, content search, caching), attachments, and queries through simple shell commands. Built with RestSharp and designed to be invoked like npm or dotnet commands.

## Features

- **Work Item Management**: Create, read, update, delete, and link work items (Features, User Stories, Bugs, Tasks, Epics)
- **WIQL Queries**: Execute raw WIQL or saved queries for advanced filtering
- **Wiki Operations**: Recursive page traversal, content search, and intelligent caching
- **Attachment Handling**: Upload, download, and link files to work items with automatic MIME detection
- **Search**: Full-text search across work item titles
- **State Management**: Update work item states with validation
- **Parent-Child Linking**: Create hierarchical relationships between work items

## Documentation for AI Tools

This repository includes [devops_cli.md](devops_cli.md) - a comprehensive CLI reference guide designed for AI agents and tools to use as conversation context. This file provides detailed command examples and workflows that AI assistants can reference when helping users interact with the DevOps Manager CLI.

## Prerequisites

- [.NET 10.0 SDK](https://dotnet.microsoft.com/download)
- Azure DevOps organization with API access
- Personal Access Token (PAT) with appropriate permissions

## Installation

### 1. Clone the repository

```bash
git clone <repository-url>
cd ItemLogger
```

### 2. Restore dependencies

```bash
cd "Devops Manager"
dotnet restore
```

### 3. Configure settings

Edit `appsettings.json` with your Azure DevOps details:

```json
{
  "DevopsConfig": {
    "Organization": "your-org",
    "Project": "your-project",
    "ApiVersion": "7.0",
    "WikiProject": "your-wiki-project",
    "WikiIdentifier": "your-wiki-id"
  }
}
```

### 4. Set up your Personal Access Token (PAT)

Store your PAT securely using .NET User Secrets:

```bash
dotnet user-secrets set "DevopsConfig:PersonalAccessToken" "your-pat-here"
```

To view stored secrets:

```bash
dotnet user-secrets list
```

### 5. Build the project

```bash
dotnet build -c Release
```

### 6. Deploy to system PATH (Recommended)

**Windows:** Run the automated publish script:

```cmd
publish.bat
```

This script will:
- Publish the application to `%USERPROFILE%\.local\publish`
- Add the directory to your user PATH variable
- Make the `devops` command available system-wide

**After running the script, restart your command prompt** for PATH changes to take effect.

**Manual deployment:**

```bash
cd "Devops Manager"
dotnet publish -c Release -o "%USERPROFILE%\.local\publish"
```

Then manually add `%USERPROFILE%\.local\publish` to your user PATH environment variable.

## Usage

**After deployment (recommended):**

```bash
devops <command> [arguments] [options]
```

**During development (from `Devops Manager/` directory):**

```bash
dotnet run -- <command> [arguments] [options]
```

**Using the published executable directly:**

```bash
%USERPROFILE%\.local\publish\devops.exe <command> [arguments] [options]
```

### Command Reference

#### Work Items

**List work items by type:**
```bash
devops list feature --top 10
devops list bug --state active
devops list userstory --assigned-to "user@example.com"
```

**Get work item details:**
```bash
devops get 42
```

**Create work items:**
```bash
# Bug
devops create bug --title "Login fails" --severity high --priority 1

# Feature
devops create feature --title "User authentication" --description "Add OAuth support"

# User Story
devops create userstory --title "As a user..." --priority 2

# Task
devops create task --title "Write unit tests" --remaining-work 8

# Epic
devops create epic --title "Q1 2026 Roadmap"
```

**Update work items:**
```bash
devops update bug 42 --title "Updated title" --severity critical
devops update task 100 --remaining-work 4
```

**Change work item state:**
```bash
devops state 42 active
devops state 42 resolved
```

**Link work items (parent-child):**
```bash
devops link 10 42  # Links item 42 as a child of 10
```

**Add comments:**
```bash
devops comment 42 --text "This is a comment"
```

#### Search & Queries

**Search by keyword:**
```bash
devops search "login bug"
```

**Run saved WIQL query:**
```bash
devops query run my-bugs
```

**Execute raw WIQL:**
```bash
devops query wiql "SELECT [System.Id], [System.Title] FROM WorkItems WHERE [System.WorkItemType] = 'Bug'"
```

**Manage saved queries:**
```bash
devops query save my-bugs "SELECT [System.Id]..."
devops query list
devops query delete my-bugs
```

#### Attachments

**Upload and link attachment:**
```bash
devops attachment upload 42 ./document.pdf
devops attachment upload 42 ./screenshot.png --comment "Error screenshot"
```

**Download attachment:**
```bash
devops attachment download <attachment-url> ./output.pdf
```

**List attachments:**
```bash
devops attachment list 42
```

#### Wiki

**Get wiki page content:**
```bash
devops wiki get /Architecture/Overview
```

**Search wiki content:**
```bash
devops wiki grep "deployment" --refresh
```

**Get wiki tree structure:**
```bash
devops wiki tree --refresh
```

#### Help

**General help:**
```bash
devops help
```

**Command-specific help:**
```bash
devops help create
devops help query
```

## Configuration

### appsettings.json

Non-sensitive configuration stored in `appsettings.json`:

- `Organization`: Azure DevOps organization name
- `Project`: Default project name
- `ApiVersion`: Azure DevOps REST API version (default: 7.0)
- `WikiProject`: Wiki project name
- `WikiIdentifier`: Wiki identifier

### User Secrets

Sensitive data (PAT) stored using .NET User Secrets:

```bash
dotnet user-secrets set "DevopsConfig:PersonalAccessToken" "<your-pat>"
```

User secrets are stored at:
- Windows: `%APPDATA%\Microsoft\UserSecrets\<user-secrets-id>\secrets.json`
- macOS/Linux: `~/.microsoft/usersecrets/<user-secrets-id>/secrets.json`

## Caching

Wiki page trees are cached locally for 12 hours at:
- Windows: `%LOCALAPPDATA%\DevopsManager\cache\`
- macOS/Linux: `~/.local/share/DevopsManager/cache/`

Use the `--refresh` flag to force a cache refresh:

```bash
devops wiki grep "search-term" --refresh
```

## Architecture

### Project Structure

```
Devops Manager/
├── Program.cs           # CLI entry point and command routing
├── DevopsService.cs     # Azure DevOps REST API service layer
├── DevopsConfig.cs      # Configuration POCO
├── Enums.cs            # Work item enums and extensions
├── JsonHelper.cs       # JSON serialization helpers
├── QueryConfig.cs      # Saved query persistence
└── appsettings.json    # Configuration file
```

### Dependencies

- **RestSharp** (v113.1.0) - HTTP client for Azure DevOps REST API
- **Newtonsoft.Json** (v13.0.4) - JSON serialization
- **Microsoft.Extensions.Configuration** (v10.0.2) - Configuration management
- **Microsoft.Extensions.Configuration.UserSecrets** (v10.0.2) - Secure credential storage

### Design Patterns

- **Service Layer**: `DevopsService` encapsulates all Azure DevOps API interactions
- **Async/Await**: All I/O operations are asynchronous
- **JSON Patch**: Work item updates use `application/json-patch+json`
- **Parallel Processing**: `Task.WhenAll` for batch operations (wiki trees, multiple queries)
- **Caching**: Local file-based cache with TTL for wiki data
- **Basic Authentication**: PAT-based authentication with Base64 encoding

## PAT Permissions

Your Personal Access Token needs the following scopes:

- **Work Items**: Read, Write, Manage
- **Wiki**: Read, Write
- **Code**: Read (for attachments)

## Troubleshooting

### "Unauthorized" errors
- Verify your PAT is set correctly: `dotnet user-secrets list`
- Ensure PAT has required permissions in Azure DevOps
- Check PAT expiration date

### "Project not found"
- Verify `Organization` and `Project` in `appsettings.json`
- Ensure you have access to the specified project

### Wiki commands fail
- Verify `WikiProject` and `WikiIdentifier` in `appsettings.json`
- Use `--refresh` flag to bypass cache issues

### Build errors
- Ensure .NET 10.0 SDK is installed: `dotnet --version`
- Run `dotnet restore` to restore NuGet packages

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Commit your changes: `git commit -m 'Add my feature'`
4. Push to the branch: `git push origin feature/my-feature`
5. Submit a pull request

## License

[Specify your license here]

## Authors

[Specify authors/contributors here]

## Acknowledgments

Built for AI agents to programmatically interact with Azure DevOps work items, wikis, and queries through a simple CLI interface.
