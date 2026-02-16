using System.Reflection;
using System.Text.RegularExpressions;
using Microsoft.Extensions.Configuration;
using Devops_Manager;

var config = new ConfigurationBuilder()
    .AddJsonFile("appsettings.json")
    .AddUserSecrets(Assembly.GetExecutingAssembly())
    .Build();

var devopsConfig = config.GetSection("DevopsConfig").Get<DevopsConfig>()
    ?? throw new InvalidOperationException("DevopsConfig section is missing from appsettings.json");

var service = new DevopsService(devopsConfig);

if (args.Length == 0)
{
    PrintHelp();
    return;
}

var command = args[0].ToLower();

try
{
    if (command is "help" or "--help" or "-help" or "-h")
    {
        PrintHelp();
        return;
    }

    var result = command switch
    {
        "list" => await HandleList(args, service),
        "get" => await HandleGet(args, service),
        "create" => await HandleCreate(args, service),
        "update" => await HandleUpdate(args, service),
        "state" => await HandleState(args, service),
        "link" => await HandleLink(args, service),
        "children" => await HandleChildren(args, service),
        "query" => await HandleQuery(args, service),
        "search" => await HandleSearch(args, service),
        "comment" => await HandleComment(args, service),
        "assign" => await HandleAssign(args, service),
        "unassign" => await HandleUnassign(args, service),
        "attachment" => await HandleAttachment(args, service),
        "fields" => await HandleFields(args, service),
        "wiki" => await HandleWiki(args, service),
        "users" => await service.GetProjectUsers(),
        "team" => await service.GetTeamMembers(),
        _ => throw new ArgumentException($"Unknown command: {command}")
    };

    Console.WriteLine(result);
}
catch (ArgumentException ex)
{
    Console.Error.WriteLine($"Error: {ex.Message}");
    Console.Error.WriteLine("Run 'help' for usage information.");
    Environment.ExitCode = 1;
}
catch (Exception ex)
{
    Console.Error.WriteLine($"Error: {ex.Message}");
    Environment.ExitCode = 1;
}

return;

// --- Command Handlers ---

static async Task<string> HandleList(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: list <type> [--top N] [--after yyyy-MM-dd]\n\n" +
            "List work items by type.\n\n" +
            "Arguments:\n" +
            "  type                   Work item type (e.g., feature, bug, user-story, \"Test Case\")\n" +
            "                         Use 'fields types' to discover available types\n\n" +
            "Options:\n" +
            "  --top, -top N          Maximum number of items to return (default: 20)\n" +
            "  --after, -after DATE   Only items created after this date (yyyy-MM-dd)");

    var type = NormalizeTypeName(args[1]);
    var top = GetOptionInt(args, "--top", 20);
    var after = GetOptionDate(args, "--after");

    return type.ToLower() switch
    {
        "feature" => await service.GetFeatures(top, after),
        "bug" => await service.GetBugs(top, after),
        "epic" => await service.GetEpics(top, after),
        _ => await service.GetWorkItems(type, top, after)
    };
}

static async Task<string> HandleGet(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: get <id>\n\n" +
            "Get a work item by ID with all details.\n\n" +
            "Arguments:\n" +
            "  id    Work item ID (numeric)");

    return await service.GetWorkItemById(ParseId(args[1]));
}

static async Task<string> HandleCreate(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: create <type> --title \"...\" [options]\n\n" +
            "Create a new work item.\n\n" +
            "Arguments:\n" +
            "  type                      Work item type (e.g., feature, bug, user-story)\n" +
            "                            Use 'fields types' to discover available types\n\n" +
            "Options:\n" +
            "  --title, -title TEXT      Title (required)\n" +
            "  --desc, -desc TEXT        Description\n" +
            "  --priority, -priority N   Priority (1-4)\n" +
            "  --state, -state STATE     Initial state\n" +
            "  --repro, -repro TEXT      Repro steps (bugs only)\n" +
            "  --severity, -severity LVL Severity: critical, high, medium, low (bugs only)");

    var type = NormalizeTypeName(args[1]);
    var title = GetOptionString(args, "--title")
        ?? throw new ArgumentException("--title is required for create");
    var desc = GetOptionString(args, "--desc");
    var priority = GetOptionPriority(args, "--priority");
    var state = GetOptionStateName(args, "--state");

    return type.ToLower() switch
    {
        "feature" => await service.CreateFeature(title, desc, priority, state),
        "bug" => await service.CreateBug(title,
            GetOptionString(args, "--repro"),
            priority,
            GetOptionSeverity(args, "--severity"),
            state),
        "epic" => await service.CreateEpic(title, desc, priority, state),
        _ => await service.CreateWorkItem(type, title, desc, priority, state)
    };
}

static async Task<string> HandleUpdate(string[] args, DevopsService service)
{
    if (args.Length < 3 || IsHelpRequest(args))
        throw new ArgumentException("Usage: update <type> <id> [options]\n\n" +
            "Update an existing work item.\n\n" +
            "Arguments:\n" +
            "  type                      Work item type (e.g., feature, bug, user-story)\n" +
            "  id                        Work item ID\n\n" +
            "Options:\n" +
            "  --title, -title TEXT      New title\n" +
            "  --desc, -desc TEXT        New description\n" +
            "  --priority, -priority N   New priority (1-4)\n" +
            "  --state, -state STATE     New state\n" +
            "  --repro, -repro TEXT      Repro steps (bugs only)\n" +
            "  --severity, -severity LVL Severity (bugs only)");

    var type = NormalizeTypeName(args[1]);
    var id = ParseId(args[2]);
    var title = GetOptionString(args, "--title");
    var desc = GetOptionString(args, "--desc");
    var priority = GetOptionPriority(args, "--priority");
    var state = GetOptionStateName(args, "--state");

    return type.ToLower() switch
    {
        "feature" => await service.UpdateFeature(id, title, desc, priority, state),
        "bug" => await service.UpdateBug(id, title,
            GetOptionString(args, "--repro"),
            priority,
            GetOptionSeverity(args, "--severity"),
            state),
        "epic" => await service.UpdateEpic(id, title, desc, priority, state),
        _ => await service.UpdateWorkItem(type, id, title, desc, priority, state)
    };
}

static async Task<string> HandleState(string[] args, DevopsService service)
{
    if (args.Length < 3 || IsHelpRequest(args))
        throw new ArgumentException("Usage: state <id> <state>\n\n" +
            "Change work item state.\n\n" +
            "Arguments:\n" +
            "  id       Work item ID\n" +
            "  state    New state (e.g., active, in-progress, resolved, closed)\n" +
            "           Use 'fields states <type>' to discover valid states");

    var id = ParseId(args[1]);
    var state = NormalizeStateName(args[2]);
    return await service.SetWorkItemState(id, state);
}

static async Task<string> HandleLink(string[] args, DevopsService service)
{
    if (args.Length < 3 || IsHelpRequest(args))
        throw new ArgumentException("Usage: link <parentId> <childId>\n\n" +
            "Link a parent work item to a child (hierarchy).\n\n" +
            "Arguments:\n" +
            "  parentId    Parent work item ID\n" +
            "  childId     Child work item ID");

    return await service.LinkParentChild(ParseId(args[1]), ParseId(args[2]));
}

static async Task<string> HandleChildren(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: children <parentId>\n\n" +
            "Get child work items of a parent.\n\n" +
            "Arguments:\n" +
            "  parentId    Parent work item ID");

    return await service.GetChildWorkItems(ParseId(args[1]));
}

static async Task<string> HandleQuery(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: query <subcommand> [options]\n\n" +
            "Subcommands:\n" +
            "  run <name> [--top N]              Run a saved query\n" +
            "  save <name> --wiql \"...\"          Save a query locally\n" +
            "  list                              List saved queries\n" +
            "  delete <name>                     Delete a saved query\n" +
            "  shared [folder]                   List Azure DevOps shared queries\n" +
            "  shared-run <id>                   Run a shared query by ID\n" +
            "  wiql \"...\" [--top N]              Run raw WIQL\n" +
            "  <type> --state <state> [--top N]  Query by type and state");

    var sub = args[1].ToLower();

    return sub switch
    {
        "run" => await HandleQueryRun(args, service),
        "save" => HandleQuerySave(args),
        "list" => HandleQueryList(),
        "delete" => HandleQueryDelete(args),
        "shared" => await HandleQueryShared(args, service),
        "shared-run" => await HandleQuerySharedRun(args, service),
        "wiql" => await HandleQueryWiql(args, service),
        _ => await HandleQueryLegacy(args, service)
    };
}

static async Task<string> HandleQueryRun(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: query run <name>");

    var name = args[2];
    var store = QueryStore.Load();
    var query = store.Get(name)
        ?? throw new ArgumentException($"Query '{name}' not found. Use 'query list' to see saved queries.");

    var top = GetOptionInt(args, "--top", 50);
    return await service.RunWiql(query.Wiql, top);
}

static string HandleQuerySave(string[] args)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: query save <name> --wiql \"...\" [--desc \"...\"]");

    var name = args[2];
    var wiql = GetOptionString(args, "--wiql")
        ?? throw new ArgumentException("--wiql is required for query save");
    var desc = GetOptionString(args, "--desc");

    var store = QueryStore.Load();
    store.Add(name, wiql, desc);
    return $"Query '{name}' saved successfully.";
}

static string HandleQueryList()
{
    var store = QueryStore.Load();
    if (store.Queries.Count == 0)
        return "No saved queries. Use 'query save <name> --wiql \"...\"' to create one.";

    var lines = store.Queries.Select(q =>
        $"  {q.Name}" + (string.IsNullOrEmpty(q.Description) ? "" : $" - {q.Description}"));
    return "Saved queries:\n" + string.Join("\n", lines);
}

static string HandleQueryDelete(string[] args)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: query delete <name>");

    var name = args[2];
    var store = QueryStore.Load();
    if (!store.Delete(name))
        throw new ArgumentException($"Query '{name}' not found.");

    return $"Query '{name}' deleted.";
}

static async Task<string> HandleQueryShared(string[] args, DevopsService service)
{
    var folder = args.Length > 2 ? args[2] : null;
    return await service.GetSharedQueries(folder);
}

static async Task<string> HandleQuerySharedRun(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: query shared-run <query-id>");

    return await service.RunSharedQuery(args[2]);
}

static async Task<string> HandleQueryWiql(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: query wiql \"SELECT ... FROM WorkItems ...\" [--top N]");

    var wiql = args[2];
    var top = GetOptionInt(args, "--top", 50);
    return await service.RunWiql(wiql, top);
}

static async Task<string> HandleQueryLegacy(string[] args, DevopsService service)
{
    var type = NormalizeTypeName(args[1]);
    var stateStr = GetOptionString(args, "--state")
        ?? throw new ArgumentException("--state is required for query <type>");
    var state = NormalizeStateName(stateStr);
    var top = GetOptionInt(args, "--top", 20);

    return await service.GetWorkItemsByState(type, state, top);
}

static async Task<string> HandleSearch(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: search <keyword> [--top N]\n\n" +
            "Search work items by title keyword.\n\n" +
            "Arguments:\n" +
            "  keyword              Search term\n\n" +
            "Options:\n" +
            "  --top, -top N        Maximum results (default: 20)");

    var keyword = args[1];
    var top = GetOptionInt(args, "--top", 20);
    return await service.SearchWorkItems(keyword, top);
}

static async Task<string> HandleComment(string[] args, DevopsService service)
{
    if (args.Length < 3 || IsHelpRequest(args))
        throw new ArgumentException("Usage: comment <subcommand> <id> [options]\n\n" +
            "Subcommands:\n" +
            "  get <id>                 Get comments on a work item\n" +
            "  add <id> --text \"...\"    Add a comment to a work item\n\n" +
            "Options:\n" +
            "  --text, -text TEXT       Comment text (required for add)");

    var sub = args[1].ToLower();
    var id = ParseId(args[2]);

    return sub switch
    {
        "get" => await service.GetComments(id),
        "add" => await service.AddComment(id,
            GetOptionString(args, "--text")
                ?? throw new ArgumentException("--text is required for comment add")),
        _ => throw new ArgumentException($"Unknown comment subcommand: {sub}")
    };
}

static async Task<string> HandleAssign(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: assign <id> --user <name>\n\n" +
            "Assign a work item to a user.\n\n" +
            "Arguments:\n" +
            "  id                   Work item ID\n\n" +
            "Options:\n" +
            "  --user, -user NAME   User name or email to assign to");

    var id = ParseId(args[1]);
    var user = GetOptionString(args, "--user")
        ?? throw new ArgumentException("--user is required for assign");
    return await service.AssignWorkItem(id, user);
}

static async Task<string> HandleUnassign(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: unassign <id>\n\n" +
            "Remove assignment from a work item.\n\n" +
            "Arguments:\n" +
            "  id    Work item ID");

    return await service.UnassignWorkItem(ParseId(args[1]));
}

static async Task<string> HandleFields(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: fields <subcommand|type> [options]\n\n" +
            "Show fields, valid states, or rules for work item types.\n\n" +
            "Subcommands:\n" +
            "  types                    List all available work item types for this project\n" +
            "  states <type>            Show valid states (highlights creation-valid states)\n" +
            "  rules <type>             Show field rules and constraints\n" +
            "  <type> [--all]           Show fields (default: required only, with allowed values)\n\n" +
            "Arguments:\n" +
            "  type                     Work item type (e.g., feature, bug, user-story, \"Test Case\")\n" +
            "                           Use 'fields types' to discover available types\n\n" +
            "Options:\n" +
            "  --all                    Show all fields, not just required ones");

    var sub = args[1].ToLower();

    if (sub == "types")
    {
        return await service.GetWorkItemTypes();
    }

    if (sub == "states")
    {
        if (args.Length < 3 || IsHelpRequest(args, 2))
            throw new ArgumentException("Usage: fields states <type>\n\n" +
                "Show valid states for a work item type.\n" +
                "States with validForCreation=true are allowed when creating a new item.\n\n" +
                "Arguments:\n" +
                "  type    Work item type (e.g., feature, bug, user-story, \"Test Case\")\n" +
                "          Use 'fields types' to discover available types");

        return await service.GetWorkItemTypeStates(NormalizeTypeName(args[2]));
    }

    if (sub == "rules")
    {
        if (args.Length < 3 || IsHelpRequest(args, 2))
            throw new ArgumentException("Usage: fields rules <type>\n\n" +
                "Show field rules and constraints for a work item type.\n" +
                "Includes conditions and actions that govern field behavior.\n\n" +
                "Arguments:\n" +
                "  type    Work item type (e.g., feature, bug, user-story, \"Test Case\")\n" +
                "          Use 'fields types' to discover available types");

        return await service.GetWorkItemTypeRules(NormalizeTypeName(args[2]));
    }

    var type = NormalizeTypeName(args[1]);
    var showAll = HasOption(args, "--all");
    return await service.GetWorkItemTypeFields(type, requiredOnly: !showAll);
}

static async Task<string> HandleAttachment(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: attachment <subcommand> [options]\n\n" +
            "Subcommands:\n" +
            "  list <workitem-id>                 List attachments on a work item\n" +
            "  info <workitem-id> [attachment-id] Get metadata (file type, AI processability)\n" +
            "  get <id> [--output path]           Download attachment to file\n" +
            "  upload <file> [--to id] [--comment] Upload file, optionally link to work item\n" +
            "  link <workitem-id> <url>           Link uploaded attachment to work item\n\n" +
            "Options:\n" +
            "  --output, -output PATH   Download destination path\n" +
            "  --to, -to ID             Work item ID to link attachment to\n" +
            "  --comment, -comment TEXT Comment for the attachment");

    var sub = args[1].ToLower();

    return sub switch
    {
        "list" => await HandleAttachmentList(args, service),
        "info" => await HandleAttachmentInfo(args, service),
        "get" => await HandleAttachmentGet(args, service),
        "upload" => await HandleAttachmentUpload(args, service),
        "link" => await HandleAttachmentLink(args, service),
        _ => throw new ArgumentException($"Unknown attachment subcommand: {sub}")
    };
}

static async Task<string> HandleAttachmentList(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: attachment list <workitem-id>");

    return await service.GetAttachments(ParseId(args[2]));
}

static async Task<string> HandleAttachmentInfo(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: attachment info <workitem-id> [attachment-id]");

    var workItemId = ParseId(args[2]);
    var attachmentId = args.Length > 3 ? args[3] : null;

    return await service.GetAttachmentInfo(workItemId, attachmentId);
}

static async Task<string> HandleAttachmentGet(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: attachment get <attachment-id> [--output path]");

    var attachmentId = args[2];
    var outputPath = GetOptionString(args, "--output");

    return await service.DownloadAttachmentToFile(attachmentId, outputPath);
}

static async Task<string> HandleAttachmentUpload(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: attachment upload <file-path> [--to workitem-id] [--comment \"...\"]");

    var filePath = args[2];
    var workItemId = GetOptionInt(args, "--to", 0);
    var comment = GetOptionString(args, "--comment");

    var uploadResult = await service.UploadAttachment(filePath);

    if (workItemId > 0)
    {
        var url = JsonHelper.GetValue(uploadResult, "url")?.ToString();
        if (url != null)
        {
            await service.LinkAttachmentToWorkItem(workItemId, url, comment);
            return $"Uploaded and linked to work item {workItemId}:\n{uploadResult}";
        }
    }

    return uploadResult;
}

static async Task<string> HandleAttachmentLink(string[] args, DevopsService service)
{
    if (args.Length < 4)
        throw new ArgumentException("Usage: attachment link <workitem-id> <attachment-url> [--comment \"...\"]");

    var workItemId = ParseId(args[2]);
    var url = args[3];
    var comment = GetOptionString(args, "--comment");

    return await service.LinkAttachmentToWorkItem(workItemId, url, comment);
}

static async Task<string> HandleWiki(string[] args, DevopsService service)
{
    if (args.Length < 2 || IsHelpRequest(args))
        throw new ArgumentException("Usage: wiki <subcommand> [options]\n\n" +
            "Subcommands:\n" +
            "  list                              List all wikis in project\n" +
            "  pages [path] [--depth N]          List wiki pages (use --depth 100 for all)\n" +
            "  get <path>                        Get page content\n" +
            "  search \"term\" [--top N]            Search wiki using Azure DevOps Search API\n" +
            "  tree [path] [--refresh]           Show full wiki tree structure\n" +
            "  grep \"term\" [path] [--max N] [--refresh]  Search within page content\n" +
            "  create <path> (--content \"...\" | --file <path>)  Create or update a page\n" +
            "  delete <path>                     Delete a page\n\n" +
            "Options:\n" +
            "  --depth, -depth N        Recursion depth (1=one level, 100=full tree)\n" +
            "  --top, -top N            Max results for search (default: 20)\n" +
            "  --max, -max N            Max pages to grep (default: 50)\n" +
            "  --refresh                Force refresh cache (12-hour cache otherwise)\n" +
            "  --content, -content TEXT Page content in markdown (inline)\n" +
            "  --file, -file PATH       Path to markdown file containing page content\n" +
            "  --comment, -comment TEXT Commit comment for create/delete");

    var sub = args[1].ToLower();

    return sub switch
    {
        "list" => await service.GetWikis(),
        "pages" => await HandleWikiPages(args, service),
        "get" => await HandleWikiGet(args, service),
        "search" => await HandleWikiSearch(args, service),
        "tree" => await HandleWikiTree(args, service),
        "grep" => await HandleWikiGrep(args, service),
        "create" or "update" => await HandleWikiCreate(args, service),
        "delete" => await HandleWikiDelete(args, service),
        _ => throw new ArgumentException($"Unknown wiki subcommand: {sub}")
    };
}

static async Task<string> HandleWikiPages(string[] args, DevopsService service)
{
    // Path is optional, but should not start with - or --
    var path = args.Length > 2 && !args[2].StartsWith("-") ? args[2] : null;
    var depth = GetOptionInt(args, "--depth", 1);
    return await service.GetWikiPages(path, depth);
}

static async Task<string> HandleWikiGet(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: wiki get <path>");

    return await service.GetWikiPageContent(args[2]);
}

static async Task<string> HandleWikiSearch(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: wiki search \"term\" [--top N]\n\n" +
            "Search wiki pages using Azure DevOps Search API.\n" +
            "Requires the Azure DevOps Search extension to be enabled.");

    var searchTerm = args[2];
    var top = GetOptionInt(args, "--top", 20);
    return await service.SearchWikiPages(searchTerm, top);
}

static async Task<string> HandleWikiTree(string[] args, DevopsService service)
{
    // Path is optional
    var path = args.Length > 2 && !args[2].StartsWith("-") ? args[2] : null;
    var forceRefresh = HasOption(args, "--refresh");
    return await service.GetAllWikiPages(path, showProgress: true, forceRefresh: forceRefresh);
}

static async Task<string> HandleWikiGrep(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: wiki grep \"term\" [path] [--max N] [--refresh]\n\n" +
            "Search within wiki page content.\n" +
            "Downloads pages and searches locally.");

    var searchTerm = args[2];
    // Path is optional, check if third argument exists and is not an option
    var path = args.Length > 3 && !args[3].StartsWith("-") ? args[3] : null;
    var maxPages = GetOptionInt(args, "--max", 50);
    var forceRefresh = HasOption(args, "--refresh");
    return await service.SearchWikiContent(searchTerm, path, maxPages, showProgress: true, forceRefresh: forceRefresh);
}

static async Task<string> HandleWikiCreate(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: wiki create <path> (--content \"...\" | --file <path>) [--comment \"...\"]");

    var path = args[2];
    var content = GetOptionString(args, "--content");
    var filePath = GetOptionString(args, "--file");
    var comment = GetOptionString(args, "--comment");

    // Either --content or --file must be provided
    if (content == null && filePath == null)
        throw new ArgumentException("Either --content or --file is required for wiki create");

    if (content != null && filePath != null)
        throw new ArgumentException("Cannot specify both --content and --file");

    // Read from file if --file is provided
    if (filePath != null)
    {
        if (!File.Exists(filePath))
            throw new FileNotFoundException($"File not found: {filePath}");

        content = await File.ReadAllTextAsync(filePath);
    }

    return await service.CreateOrUpdateWikiPage(path, content!, comment);
}

static async Task<string> HandleWikiDelete(string[] args, DevopsService service)
{
    if (args.Length < 3)
        throw new ArgumentException("Usage: wiki delete <path> [--comment \"...\"]");

    var path = args[2];
    var comment = GetOptionString(args, "--comment");

    return await service.DeleteWikiPage(path, comment);
}


// --- Parsers ---

static int ParseId(string value)
{
    if (int.TryParse(value, out var id))
        return id;
    throw new ArgumentException($"Invalid ID: {value}");
}

static string NormalizeTypeName(string input)
{
    if (string.IsNullOrWhiteSpace(input))
        throw new ArgumentException("Work item type is required.");

    input = input.Trim();

    // If already contains spaces, just title-case each word
    if (input.Contains(' '))
        return TitleCaseWords(input);

    // Known compound words that cannot be split by hyphens or camelCase
    var compoundMap = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase)
    {
        ["userstory"] = "User Story",
        ["testcase"] = "Test Case",
        ["testplan"] = "Test Plan",
        ["testsuite"] = "Test Suite",
        ["servicerequest"] = "Service Request",
    };

    if (compoundMap.TryGetValue(input.Replace("-", ""), out var mapped))
        return mapped;

    // Split on hyphens: "user-story" -> "User Story"
    if (input.Contains('-'))
        return TitleCaseWords(input.Replace('-', ' '));

    // Split on camelCase boundaries: "UserStory" -> "User Story"
    var camelSplit = Regex.Replace(input, "([a-z])([A-Z])", "$1 $2");
    if (camelSplit.Contains(' '))
        return TitleCaseWords(camelSplit);

    // Single word: "bug" -> "Bug"
    return TitleCaseWords(input);
}

static string NormalizeStateName(string input)
{
    if (string.IsNullOrWhiteSpace(input))
        throw new ArgumentException("State is required.");

    input = input.Trim();

    // If already contains spaces, title-case and fix abbreviations
    if (input.Contains(' '))
        return FixAbbreviations(TitleCaseWords(input));

    // Known compound states that need special handling (backward compat)
    var compoundMap = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase)
    {
        ["requiresmoreinfo"] = "Requires More Info",
        ["requirementsgathering"] = "Requirements Gathering",
        ["rgbacklog"] = "RG Backlog",
        ["devapproved"] = "Dev Approved",
        ["readyfordev"] = "Ready for Dev",
        ["devtodo"] = "Dev To Do",
        ["devinprogress"] = "Dev In Progress",
        ["codereview"] = "Code Review",
        ["onhold"] = "On Hold",
        ["awsondev"] = "AWS (on Dev)",
        ["signedoffondev"] = "Signed off on Dev",
        ["awsonuat"] = "AWS (on UAT)",
        ["signedoffonuat"] = "Signed off on UAT",
        ["awsonprod"] = "AWS (on Prod)",
        ["signedoffonprod"] = "Signed off on Prod",
        ["awsonclientsite"] = "AWS (on Client Site)",
        ["inprogress"] = "In Progress",
        ["businessapproved"] = "Business Approved",
        ["readyforqa"] = "Ready For QA",
        ["qainprogress"] = "QA In Progress",
        ["readytodeploytotestprod"] = "Ready to Deploy to Test/Prod",
        ["readytodeploytouat"] = "Ready to Deploy to UAT",
        ["qapassed"] = "QA Passed",
    };

    if (compoundMap.TryGetValue(input.Replace("-", ""), out var mapped))
        return mapped;

    // Split on hyphens: "in-progress" -> "In Progress"
    if (input.Contains('-'))
        return FixAbbreviations(TitleCaseWords(input.Replace('-', ' ')));

    // Split on camelCase: "InProgress" -> "In Progress"
    var camelSplit = Regex.Replace(input, "([a-z])([A-Z])", "$1 $2");
    if (camelSplit.Contains(' '))
        return FixAbbreviations(TitleCaseWords(camelSplit));

    // Single word: "active" -> "Active"
    return FixAbbreviations(TitleCaseWords(input));
}

static string TitleCaseWords(string input)
{
    return string.Join(" ", input.Split(' ', StringSplitOptions.RemoveEmptyEntries)
        .Select(w => char.ToUpper(w[0]) + w[1..].ToLower()));
}

static string FixAbbreviations(string input)
{
    // Fix known abbreviations that should remain uppercase
    var abbreviations = new Dictionary<string, string>(StringComparer.Ordinal)
    {
        ["Qa"] = "QA", ["Uat"] = "UAT", ["Aws"] = "AWS", ["Rg"] = "RG"
    };

    foreach (var (wrong, correct) in abbreviations)
    {
        input = input.Replace($" {wrong} ", $" {correct} ")
                     .Replace($" {wrong}", $" {correct}");
        if (input.StartsWith(wrong))
            input = correct + input[wrong.Length..];
    }

    return input;
}

static Priority ParsePriority(string value) => value.ToLower() switch
{
    "1" or "one" => Priority.One,
    "2" or "two" => Priority.Two,
    "3" or "three" => Priority.Three,
    "4" or "four" => Priority.Four,
    _ => throw new ArgumentException($"Unknown priority: {value}. Use: 1, 2, 3, 4")
};

static BugSeverity ParseSeverity(string value) => value.ToLower() switch
{
    "critical" => BugSeverity.Critical,
    "high" => BugSeverity.High,
    "medium" => BugSeverity.Medium,
    "low" => BugSeverity.Low,
    _ => throw new ArgumentException($"Unknown severity: {value}. Use: critical, high, medium, low")
};

// --- Help helpers ---

static bool IsHelpRequest(string[] args, int index = 1)
{
    if (args.Length <= index) return false;
    var arg = args[index].ToLower();
    return arg is "-help" or "--help" or "-h" or "help";
}

// --- Option helpers ---

static string NormalizeOption(string option)
{
    // Support both -option and --option formats
    if (option.StartsWith("--"))
        return option;
    if (option.StartsWith("-"))
        return "-" + option; // Convert -option to --option
    return "--" + option;
}

static bool MatchesOption(string arg, string option)
{
    // Match both -option and --option formats
    var normalized = NormalizeOption(option);
    var singleDash = normalized.TrimStart('-');
    return arg.Equals($"--{singleDash}", StringComparison.OrdinalIgnoreCase) ||
           arg.Equals($"-{singleDash}", StringComparison.OrdinalIgnoreCase);
}

static string? GetOptionString(string[] args, string option)
{
    for (int i = 0; i < args.Length - 1; i++)
    {
        if (MatchesOption(args[i], option))
            return args[i + 1];
    }
    return null;
}

static int GetOptionInt(string[] args, string option, int defaultValue)
{
    var value = GetOptionString(args, option);
    if (value is null) return defaultValue;
    if (int.TryParse(value, out var result)) return result;
    throw new ArgumentException($"Invalid integer for {option}: {value}");
}

static DateTime? GetOptionDate(string[] args, string option)
{
    var value = GetOptionString(args, option);
    if (value is null) return null;
    if (DateTime.TryParse(value, out var result)) return result;
    throw new ArgumentException($"Invalid date for {option}: {value}. Use: yyyy-MM-dd");
}

static bool HasOption(string[] args, string option)
{
    return args.Any(arg => arg.Equals(option, StringComparison.OrdinalIgnoreCase));
}

static Priority? GetOptionPriority(string[] args, string option)
{
    var value = GetOptionString(args, option);
    return value is null ? null : ParsePriority(value);
}

static string? GetOptionStateName(string[] args, string option)
{
    var value = GetOptionString(args, option);
    return value is null ? null : NormalizeStateName(value);
}

static BugSeverity? GetOptionSeverity(string[] args, string option)
{
    var value = GetOptionString(args, option);
    return value is null ? null : ParseSeverity(value);
}

// --- Help ---

static void PrintHelp()
{
    Console.WriteLine("""
    DevOps Manager CLI
    ==================

    Usage: devops <command> [subcommand] [options]

    Commands:
      list <type> [--top N] [--after yyyy-MM-dd]    List work items by type
      get <id>                                       Get a work item by ID
      create <type> --title "..." [options]          Create a work item
      update <type> <id> [options]                   Update a work item
      state <id> <state>                             Set work item state
      link <parentId> <childId>                      Link parent to child
      children <parentId>                            Get child work items
      fields types                                       List available work item types
      fields <type> [--all]                            Show fields for a type (with allowed values)
      fields states <type>                             Show valid states (creation guidance)
      fields rules <type>                              Show field rules and constraints
      search "keyword" [--top N]                     Search by keyword
      comment get <id>                               Get comments on a work item
      comment add <id> --text "..."                  Add a comment
      assign <id> --user "name"                      Assign a work item
      unassign <id>                                  Unassign a work item
      users                                          List project users
      team                                           List team members
      help                                           Show this help

    Query Commands:
      query run <name> [--top N]                     Run a saved query
      query save <name> --wiql "..." [--desc "..."]  Save a query locally
      query list                                     List saved queries
      query delete <name>                            Delete a saved query
      query shared [folder]                          List Azure DevOps shared queries
      query shared-run <id>                          Run a shared query by ID
      query wiql "..." [--top N]                     Run raw WIQL
      query <type> --state <state> [--top N]         Query by type and state

    Attachment Commands:
      attachment list <workitem-id>                  List attachments on a work item
      attachment info <workitem-id> [attachment-id]  Get metadata (file type, AI processability)
      attachment get <id> [--output path]            Download attachment to file
      attachment upload <file> [--to id] [--comment] Upload file, optionally link to work item
      attachment link <workitem-id> <url>            Link uploaded attachment to work item

    Wiki Commands:
      wiki list                                      List all wikis in project
      wiki pages [path] [--depth N]                  List wiki pages (default depth: 1)
      wiki get <path>                                Get page content
      wiki search "term" [--top N]                   Search wiki using Azure DevOps Search API
      wiki tree [path]                               Show full wiki tree structure
      wiki grep "term" [path] [--max N]              Search within page content
      wiki create <path> (--content "..." | --file <path>) [--comment]  Create or update wiki page
      wiki delete <path> [--comment]                 Delete a wiki page

    Types: Use any type from your project. Run 'fields types' to discover available types.
           Input formats: feature, user-story, UserStory, "User Story"
    States: Use any state valid for your type. Run 'fields states <type>' to discover them.
            Input formats: active, in-progress, InProgress, "In Progress"
    Priority: 1, 2, 3, 4
    Severity (bugs): critical, high, medium, low

    Create/Update Options:
      --title "..."          Title (required for create)
      --desc "..."           Description
      --priority <1-4>       Priority level
      --state <state>        Initial state
      --repro "..."          Repro steps (bugs only)
      --severity <level>     Severity (bugs only)

    Examples:
      list feature --top 10
      get 42
      create feature --title "Add login page" --desc "OAuth integration"
      create bug --title "Crash on save" --severity high --priority 1
      update bug 42 --state active --severity critical
      state 42 resolved
      link 10 42
      children 10
      search "login" --top 10
      comment add 42 --text "Fixed in latest build"
      assign 42 --user "John Doe"

    Fields Examples:
      fields types                                    List all work item types for this project
      fields bug                                      Show required fields for bugs
      fields feature --all                            Show all fields for features
      fields states user-story                        Show valid states for user stories
      fields rules task                               Show field rules for tasks

    Query Examples:
      query save my-items --wiql "SELECT [System.Id] FROM WorkItems WHERE [System.AssignedTo] = @me"
      query run my-items --top 20
      query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'" --top 10
      query shared "Shared Queries"
      query shared-run abc-123-def
      query feature --state active --top 5

    Wiki Examples:
      wiki tree                                      Show entire wiki structure (cached 12h)
      wiki tree --refresh                            Force refresh cache
      wiki search "timesheet"                        Search for "timesheet" pages
      wiki grep "expenses" "/Wiki/Product"           Search page content under Product
      wiki get "/Wiki/Legal Interact/General Wiki"   Get specific page content
      wiki create "/Wiki/NewPage" --file content.md  Create page from markdown file
      wiki create "/Wiki/NewPage" --content "# Title" --comment "Initial version"
    """);

}
