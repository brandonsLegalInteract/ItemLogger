using Newtonsoft.Json.Linq;
using RestSharp;
using RestSharp.Authenticators;

namespace Devops_Manager;

public class DevopsService
{
    private RestClient? _client;
    private DevopsConfig _config;

    public DevopsService(DevopsConfig config)
    {
        _config = config;
        Initialize();
    }

    public void Initialize()
    {
        var httpClient = new HttpClient();

        var options = new RestClientOptions(_config.BaseUrl)
        {
            Authenticator = new HttpBasicAuthenticator("", _config.PersonalAccessToken)
        };

        _client = new RestClient(httpClient, options);
    }

    // --- Features (Agile) ---

    public async Task<string> GetFeatures(int top = 20, DateTime? afterDate = null)
        => await GetWorkItemsByType("Feature", top, afterDate);

    public async Task<T?> GetFeatures<T>(int top = 20, DateTime? afterDate = null)
        => JsonHelper.Deserialize<T>(await GetFeatures(top, afterDate));

    public async Task<string> CreateFeature(string title, string? description = null,
        Priority? priority = null, string? state = null)
        => await CreateWorkItem("Feature", title, description, priority: priority, state: state);

    public async Task<string> UpdateFeature(int id, string? title = null, string? description = null,
        Priority? priority = null, string? state = null)
        => await UpdateWorkItem(id, title, description, priority: priority, state: state);

    // --- Bugs (Agile) ---

    public async Task<string> GetBugs(int top = 20, DateTime? afterDate = null)
        => await GetWorkItemsByType("Bug", top, afterDate);

    public async Task<T?> GetBugs<T>(int top = 20, DateTime? afterDate = null)
        => JsonHelper.Deserialize<T>(await GetBugs(top, afterDate));

    public async Task<string> CreateBug(string title, string? reproSteps = null,
        Priority? priority = null, BugSeverity? severity = null, string? state = null)
    {
        var fields = BuildPatchFields(title, state: state, priority: priority);
        if (reproSteps is not null)
            fields.Add(PatchOp("add", "/fields/Microsoft.VSTS.TCM.ReproSteps", reproSteps));
        if (severity.HasValue)
            fields.Add(PatchOp("add", "/fields/Microsoft.VSTS.Common.Severity", severity.Value.ToApiString()));

        return await CreateWorkItemRaw("Bug", fields);
    }

    public async Task<string> UpdateBug(int id, string? title = null, string? reproSteps = null,
        Priority? priority = null, BugSeverity? severity = null, string? state = null)
    {
        var fields = BuildPatchFields(title, state: state, priority: priority);
        if (reproSteps is not null)
            fields.Add(PatchOp("replace", "/fields/Microsoft.VSTS.TCM.ReproSteps", reproSteps));
        if (severity.HasValue)
            fields.Add(PatchOp("replace", "/fields/Microsoft.VSTS.Common.Severity", severity.Value.ToApiString()));

        return await UpdateWorkItemRaw(id, fields);
    }

    // --- Epics (Agile) ---

    public async Task<string> GetEpics(int top = 20, DateTime? afterDate = null)
        => await GetWorkItemsByType("Epic", top, afterDate);

    public async Task<T?> GetEpics<T>(int top = 20, DateTime? afterDate = null)
        => JsonHelper.Deserialize<T>(await GetEpics(top, afterDate));

    public async Task<string> CreateEpic(string title, string? description = null,
        Priority? priority = null, string? state = null)
        => await CreateWorkItem("Epic", title, description, priority: priority, state: state);

    public async Task<string> UpdateEpic(int id, string? title = null, string? description = null,
        Priority? priority = null, string? state = null)
        => await UpdateWorkItem(id, title, description, priority: priority, state: state);

    // --- Generic work item operations (for any type) ---

    public async Task<string> GetWorkItems(string type, int top = 20, DateTime? afterDate = null)
        => await GetWorkItemsByType(type, top, afterDate);

    public async Task<T?> GetWorkItems<T>(string type, int top = 20, DateTime? afterDate = null)
        => JsonHelper.Deserialize<T>(await GetWorkItems(type, top, afterDate));

    public async Task<string> CreateWorkItem(string type, string title, string? description = null,
        Priority? priority = null, string? state = null)
    {
        var fields = BuildPatchFields(title, description, state: state, priority: priority);
        return await CreateWorkItemRaw(type, fields);
    }

    public async Task<string> UpdateWorkItem(string type, int id, string? title = null,
        string? description = null, Priority? priority = null, string? state = null)
        => await UpdateWorkItem(id, title, description, priority, state);

    // --- Work Item Type Fields ---

    public async Task<string> GetWorkItemTypeFields(string type, bool requiredOnly = true)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitemtypes/{type}/fields", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$expand", "all");

        var response = await ExecuteWithCheck(client, request);

        var json = JObject.Parse(response.Content ?? "{}");
        var fields = json["value"]?.ToArray() ?? [];

        var result = fields
            .Select(f => new
            {
                referenceName = f["referenceName"]?.ToString(),
                name = f["name"]?.ToString(),
                type = f["type"]?.ToString(),
                alwaysRequired = f["alwaysRequired"]?.Value<bool>() ?? false,
                defaultValue = f["defaultValue"]?.ToString(),
                helpText = f["helpText"]?.ToString(),
                allowedValues = f["allowedValues"]?.ToObject<string[]>() ?? Array.Empty<string>()
            })
            .Where(f => !requiredOnly || f.alwaysRequired)
            .OrderByDescending(f => f.alwaysRequired)
            .ThenBy(f => f.name)
            .ToList();

        return JsonHelper.Serialize(result);
    }

    public async Task<string> GetWorkItemTypeStates(string type)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitemtypes/{type}/states", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await ExecuteWithCheck(client, request);

        var json = JObject.Parse(response.Content ?? "{}");
        var states = json["value"]?.ToArray() ?? [];

        var result = states
            .Select(s => new
            {
                name = s["name"]?.ToString(),
                color = s["color"]?.ToString(),
                category = s["category"]?.ToString(),
                validForCreation = s["category"]?.ToString() == "Proposed"
            })
            .OrderBy(s => s.category)
            .ThenBy(s => s.name)
            .ToList();

        return JsonHelper.Serialize(result);
    }

    public async Task<string> GetWorkItemTypeRules(string type)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitemtypes/{type}/rules", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion + "-preview");

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> GetWorkItemTypes()
    {
        var client = GetClient();

        var request = new RestRequest("/wit/workitemtypes", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await ExecuteWithCheck(client, request);

        var json = JObject.Parse(response.Content ?? "{}");
        var types = json["value"]?.ToArray() ?? [];

        var result = types
            .Select(t => new
            {
                name = t["name"]?.ToString(),
                description = t["description"]?.ToString()
            })
            .OrderBy(t => t.name)
            .ToList();

        return JsonHelper.Serialize(result);
    }

    // --- State transitions (works for any work item type) ---

    public async Task<string> SetWorkItemState(int id, string state)
        => await UpdateWorkItemRaw(id, [PatchOp("replace", "/fields/System.State", state)]);

    public async Task<string> ActivateWorkItem(int id)
        => await SetWorkItemState(id, "Active");

    public async Task<string> ResolveWorkItem(int id)
        => await SetWorkItemState(id, "Resolved");

    public async Task<string> CloseWorkItem(int id)
        => await SetWorkItemState(id, "Closed");

    public async Task<string> RemoveWorkItem(int id)
        => await SetWorkItemState(id, "Removed");

    // --- Linking & Hierarchy ---

    public async Task<string> LinkParentChild(int parentId, int childId)
    {
        var patchFields = new List<object>
        {
            new
            {
                op = "add",
                path = "/relations/-",
                value = new
                {
                    rel = "System.LinkTypes.Hierarchy-Forward",
                    url = $"{_config.BaseUrl}/wit/workitems/{childId}"
                }
            }
        };

        return await UpdateWorkItemRaw(parentId, patchFields);
    }

    public async Task<string> GetChildWorkItems(int parentId)
    {
        var client = GetClient();

        var request = new RestRequest("/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddJsonBody(new
        {
            query = "SELECT [System.Id], [System.Title], [System.State], [System.WorkItemType] " +
                    "FROM WorkItemLinks " +
                    $"WHERE [Source].[System.Id] = {parentId} " +
                    "AND [System.Links.LinkType] = 'System.LinkTypes.Hierarchy-Forward' " +
                    "MODE (MustContain)"
        });

        var response = await ExecuteWithCheck(client, request);

        var targetIds = JsonHelper.GetValues(response.Content, "workItemRelations[*].target.id")
            .Where(id => id.Type != JTokenType.Null)
            .Select(id => id.Value<int>())
            .ToArray();

        if (targetIds.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(targetIds, "System.Id", "System.Title", "System.State", "System.WorkItemType");
    }

    // --- Querying ---

    public async Task<string> GetWorkItemsByState(string type, string state, int top = 20)
    {
        var client = GetClient();

        var request = new RestRequest("/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$top", top.ToString());
        request.AddJsonBody(new
        {
            query = "SELECT [System.Id] " +
                    "FROM WorkItems " +
                    $"WHERE [System.WorkItemType] = '{type.Replace("'", "''")}' " +
                    $"AND [System.State] = '{state.Replace("'", "''")}' " +
                    "ORDER BY [System.Id] DESC"
        });

        var response = await ExecuteWithCheck(client, request);
        var ids = JsonHelper.GetValues(response.Content, "workItems[*].id")
            .Select(id => id.Value<int>())
            .ToArray();

        if (ids.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(ids, "System.Id", "System.Title", "System.State");
    }

    public async Task<string> SearchWorkItems(string keyword, int top = 20)
    {
        var client = GetClient();

        var request = new RestRequest("/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$top", top.ToString());
        request.AddJsonBody(new
        {
            query = "SELECT [System.Id] " +
                    "FROM WorkItems " +
                    $"WHERE [System.Title] CONTAINS '{keyword.Replace("'", "''")}' " +
                    "ORDER BY [System.Id] DESC"
        });

        var response = await ExecuteWithCheck(client, request);
        var ids = JsonHelper.GetValues(response.Content, "workItems[*].id")
            .Select(id => id.Value<int>())
            .ToArray();

        if (ids.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType");
    }

    // --- Comments ---

    public async Task<string> GetComments(int workItemId)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitems/{workItemId}/comments", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion + "-preview.4");

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> AddComment(int workItemId, string text)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitems/{workItemId}/comments", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion + "-preview.4");
        request.AddJsonBody(new { text });

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    // --- Assignment & Users ---

    public async Task<string> GetTeamMembers()
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddJsonBody(new
        {
            query = "SELECT [System.AssignedTo] " +
                    "FROM WorkItems " +
                    "WHERE [System.TeamProject] = @project " +
                    "GROUP BY [System.AssignedTo]"
        });

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> GetProjectUsers()
    {
        var client = GetClient();

        // Uses the Teams API to get members - base URL is org-level, not project-scoped
        var options = new RestClientOptions($"https://dev.azure.com/{_config.Organization}/_apis")
        {
            Authenticator = new HttpBasicAuthenticator("", _config.PersonalAccessToken)
        };
        var orgClient = new RestClient(new HttpClient(), options);

        var teamsRequest = new RestRequest($"/projects/{_config.Project}/teams", Method.Get);
        teamsRequest.AddQueryParameter("api-version", _config.ApiVersion);

        var teamsResponse = await ExecuteWithCheck(orgClient, teamsRequest);
        var teamIds = JsonHelper.GetValues(teamsResponse.Content, "value[*].id")
            .Select(id => id.Value<string>())
            .ToArray();

        if (teamIds.Length == 0)
            return "[]";

        // Get members of the first team (default team)
        var membersRequest = new RestRequest($"/projects/{_config.Project}/teams/{teamIds[0]}/members", Method.Get);
        membersRequest.AddQueryParameter("api-version", _config.ApiVersion);

        var membersResponse = await ExecuteWithCheck(orgClient, membersRequest);
        return JsonHelper.PrettyPrint(membersResponse.Content);
    }

    public async Task<string> AssignWorkItem(int id, string assignee)
        => await UpdateWorkItemRaw(id, [PatchOp("replace", "/fields/System.AssignedTo", assignee)]);

    public async Task<string> UnassignWorkItem(int id)
        => await UpdateWorkItemRaw(id, [PatchOp("replace", "/fields/System.AssignedTo", "")]);

    // --- Queries (Azure DevOps Shared Queries) ---

    public async Task<string> GetSharedQueries(string? folderPath = null)
    {
        var client = GetClient();

        var path = string.IsNullOrEmpty(folderPath) ? "/queries" : $"/queries/{folderPath}";
        var request = new RestRequest($"/wit{path}", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$depth", "2");
        request.AddQueryParameter("$expand", "minimal");

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> RunSharedQuery(string queryId)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/wiql/{queryId}", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await ExecuteWithCheck(client, request);
        var ids = JsonHelper.GetValues(response.Content, "workItems[*].id")
            .Select(id => id.Value<int>())
            .ToArray();

        if (ids.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType", "System.AssignedTo");
    }

    public async Task<string> RunWiql(string wiql, int top = 50)
    {
        var client = GetClient();

        var request = new RestRequest("/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$top", top.ToString());
        request.AddJsonBody(new { query = wiql });

        var response = await ExecuteWithCheck(client, request);
        var ids = JsonHelper.GetValues(response.Content, "workItems[*].id")
            .Select(id => id.Value<int>())
            .ToArray();

        if (ids.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(ids, "System.Id", "System.Title", "System.State", "System.WorkItemType", "System.AssignedTo");
    }

    // --- Attachments ---

    public async Task<string> GetAttachments(int workItemId)
    {
        var workItem = await GetWorkItemById(workItemId);
        var json = JObject.Parse(workItem);
        var relations = json["relations"]?.ToArray() ?? [];

        var attachments = relations
            .Where(r => r["rel"]?.ToString() == "AttachedFile")
            .Select(r => new
            {
                name = r["attributes"]?["name"]?.ToString(),
                id = ExtractAttachmentId(r["url"]?.ToString()),
                url = r["url"]?.ToString(),
                size = r["attributes"]?["resourceSize"]?.Value<long>(),
                comment = r["attributes"]?["comment"]?.ToString()
            })
            .ToList();

        return JsonHelper.Serialize(attachments);
    }

    public async Task<(byte[] data, string fileName)> DownloadAttachment(string attachmentId)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/attachments/{attachmentId}", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await client.ExecuteAsync(request);
        if (!response.IsSuccessful)
            throw new HttpRequestException($"Failed to download attachment: {response.StatusDescription}");

        var fileName = "attachment";
        if (response.ContentHeaders?.FirstOrDefault(h => h.Name == "Content-Disposition")?.Value is string disposition)
        {
            var match = System.Text.RegularExpressions.Regex.Match(disposition, @"filename=""?([^""]+)""?");
            if (match.Success)
                fileName = match.Groups[1].Value;
        }

        return (response.RawBytes ?? [], fileName);
    }

    public async Task<string> DownloadAttachmentToFile(string attachmentId, string? outputPath = null)
    {
        var (data, fileName) = await DownloadAttachment(attachmentId);

        var finalPath = outputPath ?? Path.Combine(Environment.CurrentDirectory, fileName);
        await File.WriteAllBytesAsync(finalPath, data);

        return $"Downloaded to: {finalPath} ({data.Length:N0} bytes)";
    }

    public async Task<string> UploadAttachment(string filePath, string? fileName = null)
    {
        if (!File.Exists(filePath))
            throw new FileNotFoundException($"File not found: {filePath}");

        var client = GetClient();
        var actualFileName = fileName ?? Path.GetFileName(filePath);
        var fileBytes = await File.ReadAllBytesAsync(filePath);

        var request = new RestRequest("/wit/attachments", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("fileName", actualFileName);
        request.AddHeader("Content-Type", "application/octet-stream");
        request.AddBody(fileBytes, ContentType.Binary);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> LinkAttachmentToWorkItem(int workItemId, string attachmentUrl, string? comment = null)
    {
        var patchFields = new List<object>
        {
            new
            {
                op = "add",
                path = "/relations/-",
                value = new
                {
                    rel = "AttachedFile",
                    url = attachmentUrl,
                    attributes = new { comment = comment ?? "" }
                }
            }
        };

        return await UpdateWorkItemRaw(workItemId, patchFields);
    }

    public async Task<string> GetAttachmentInfo(int workItemId, string? attachmentId = null)
    {
        var attachmentsJson = await GetAttachments(workItemId);
        var attachments = JsonHelper.Deserialize<List<AttachmentInfo>>(attachmentsJson) ?? [];

        if (attachmentId != null)
            attachments = attachments.Where(a => a.Id == attachmentId).ToList();

        var enriched = attachments.Select(a => new
        {
            a.Name,
            a.Id,
            a.Url,
            sizeBytes = a.Size,
            sizeFormatted = FormatFileSize(a.Size ?? 0),
            a.Comment,
            extension = Path.GetExtension(a.Name)?.ToLower(),
            mimeType = GetMimeType(a.Name),
            category = CategorizeFile(a.Name),
            aiProcessable = IsAiProcessable(a.Name),
            aiNotes = GetAiNotes(a.Name)
        }).ToList();

        return JsonHelper.Serialize(enriched);
    }

    private static string FormatFileSize(long bytes)
    {
        string[] sizes = ["B", "KB", "MB", "GB"];
        int order = 0;
        double size = bytes;
        while (size >= 1024 && order < sizes.Length - 1)
        {
            order++;
            size /= 1024;
        }
        return $"{size:0.##} {sizes[order]}";
    }

    private static string GetMimeType(string? fileName)
    {
        var ext = Path.GetExtension(fileName)?.ToLower();
        return ext switch
        {
            ".jpg" or ".jpeg" => "image/jpeg",
            ".png" => "image/png",
            ".gif" => "image/gif",
            ".webp" => "image/webp",
            ".svg" => "image/svg+xml",
            ".pdf" => "application/pdf",
            ".doc" => "application/msword",
            ".docx" => "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
            ".xls" => "application/vnd.ms-excel",
            ".xlsx" => "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
            ".txt" => "text/plain",
            ".json" => "application/json",
            ".xml" => "application/xml",
            ".mp4" => "video/mp4",
            ".mov" => "video/quicktime",
            ".avi" => "video/x-msvideo",
            ".webm" => "video/webm",
            ".mp3" => "audio/mpeg",
            ".wav" => "audio/wav",
            ".zip" => "application/zip",
            _ => "application/octet-stream"
        };
    }

    private static string CategorizeFile(string? fileName)
    {
        var ext = Path.GetExtension(fileName)?.ToLower();
        return ext switch
        {
            ".jpg" or ".jpeg" or ".png" or ".gif" or ".webp" or ".svg" or ".bmp" => "image",
            ".mp4" or ".mov" or ".avi" or ".webm" or ".mkv" or ".wmv" => "video",
            ".mp3" or ".wav" or ".ogg" or ".flac" or ".aac" => "audio",
            ".pdf" => "pdf",
            ".doc" or ".docx" or ".txt" or ".rtf" => "document",
            ".xls" or ".xlsx" or ".csv" => "spreadsheet",
            ".zip" or ".rar" or ".7z" or ".tar" or ".gz" => "archive",
            ".json" or ".xml" or ".yaml" or ".yml" => "data",
            _ => "other"
        };
    }

    private static bool IsAiProcessable(string? fileName)
    {
        var category = CategorizeFile(fileName);
        return category is "image" or "pdf" or "document" or "data" or "spreadsheet";
    }

    private static string GetAiNotes(string? fileName)
    {
        var category = CategorizeFile(fileName);
        return category switch
        {
            "image" => "Can be processed by vision-capable AI models",
            "video" => "Video files cannot be directly processed by most AI tools. Consider extracting key frames or providing a description",
            "audio" => "Audio files cannot be directly processed. Consider transcribing the audio first",
            "pdf" => "PDF can be processed. Text extraction or OCR may be applied",
            "document" => "Document can be processed. Text will be extracted",
            "spreadsheet" => "Spreadsheet can be processed. Data will be extracted as text/CSV",
            "archive" => "Archive must be extracted first to access contents",
            "data" => "Structured data file can be parsed and analyzed",
            _ => "File type may require special handling"
        };
    }

    private static string? ExtractAttachmentId(string? url)
    {
        if (string.IsNullOrEmpty(url)) return null;
        var match = System.Text.RegularExpressions.Regex.Match(url, @"/attachments/([a-f0-9-]+)");
        return match.Success ? match.Groups[1].Value : null;
    }

    private class AttachmentInfo
    {
        public string? Name { get; set; }
        public string? Id { get; set; }
        public string? Url { get; set; }
        public long? Size { get; set; }
        public string? Comment { get; set; }
    }

    // --- Wiki ---

    public async Task<string> GetWikis()
    {
        var client = GetWikiClient();

        var request = new RestRequest("/wiki/wikis", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> GetWikiPages(string? path = null, int? depth = null)
    {
        var wikiId = _config.WikiIdentifier
            ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");

        var client = GetWikiClient();

        var request = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        var recursion = depth switch
        {
            null or 1 => "oneLevel",
            >= 100 => "full",
            _ => depth.ToString()
        };
        request.AddQueryParameter("recursionLevel", recursion);

        if (!string.IsNullOrEmpty(path))
            request.AddQueryParameter("path", NormalizeWikiPath(path));

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> GetWikiPageContent(string path, bool includeContent = true)
    {
        var wikiId = _config.WikiIdentifier
            ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");

        var client = GetWikiClient();

        var request = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("path", NormalizeWikiPath(path));
        request.AddQueryParameter("includeContent", includeContent.ToString().ToLower());

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> CreateOrUpdateWikiPage(string path, string content, string? comment = null)
    {
        var wikiId = _config.WikiIdentifier
            ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");

        var client = GetWikiClient();
        var normalizedPath = NormalizeWikiPath(path);

        // First try to get the page to get the eTag for updates
        string? eTag = null;
        try
        {
            var getRequest = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Get);
            getRequest.AddQueryParameter("api-version", _config.ApiVersion);
            getRequest.AddQueryParameter("path", normalizedPath);
            var getResponse = await client.ExecuteAsync(getRequest);
            if (getResponse.IsSuccessful)
            {
                eTag = getResponse.Headers?.FirstOrDefault(h => h.Name == "ETag")?.Value?.ToString();
            }
        }
        catch { /* Page doesn't exist, will create */ }

        var request = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Put);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("path", normalizedPath);
        if (!string.IsNullOrEmpty(comment))
            request.AddQueryParameter("comment", comment);

        request.AddHeader("Content-Type", "application/json");
        if (eTag != null)
            request.AddHeader("If-Match", eTag);

        request.AddJsonBody(new { content });

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<string> DeleteWikiPage(string path, string? comment = null)
    {
        var wikiId = _config.WikiIdentifier
            ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");

        var client = GetWikiClient();

        var request = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Delete);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("path", NormalizeWikiPath(path));
        if (!string.IsNullOrEmpty(comment))
            request.AddQueryParameter("comment", comment);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    /// <summary>
    /// Search wiki pages using Azure DevOps Search API.
    /// Requires the Azure DevOps Search extension to be enabled.
    /// </summary>
    public async Task<string> SearchWikiPages(string searchText, int top = 20)
    {
        // Uses the search API at almsearch.dev.azure.com
        var options = new RestClientOptions($"https://almsearch.dev.azure.com/{_config.Organization}/{_config.WikiProject ?? _config.Project}/_apis")
        {
            Authenticator = new HttpBasicAuthenticator("", _config.PersonalAccessToken)
        };
        var searchClient = new RestClient(new HttpClient(), options);

        var request = new RestRequest("/search/wikisearchresults", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddJsonBody(new
        {
            searchText,
            top = top,
            filters = new { },
            includeFacets = false
        });

        var response = await ExecuteWithCheck(searchClient, request);
        
        // Parse and format results
        var json = JObject.Parse(response.Content ?? "{}");
        var results = json["results"]?.Select(r => new
        {
            path = r["path"]?.ToString(),
            fileName = r["fileName"]?.ToString(),
            project = r["project"]?["name"]?.ToString(),
            wiki = r["wiki"]?["name"]?.ToString(),
            hits = r["hits"]?.Select(h => new
            {
                fieldName = h["fieldReferenceName"]?.ToString(),
                highlights = h["highlights"]?.Select(hl => hl.ToString())
            })
        }).ToList();

        if (results == null || results.Count == 0)
            return "[]";
        
        return JsonHelper.Serialize(results);
    }

    /// <summary>
    /// Get all wiki pages recursively as a flat list of paths.
    /// Solves the depth limitation by recursively traversing subpages.
    /// Optimized with parallel API calls for better performance.
    /// Now includes caching with 12-hour expiration.
    /// </summary>
    public async Task<string> GetAllWikiPages(string? rootPath = null, bool showProgress = true, bool forceRefresh = false)
    {
        var wikiId = _config.WikiIdentifier
            ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");
        
        rootPath = rootPath ?? "/";
        var cachePath = GetCachePath(wikiId, rootPath);

        // Try to load from cache unless force refresh
        if (!forceRefresh)
        {
            var cached = TryLoadCache(cachePath);
            if (cached != null)
            {
                if (showProgress)
                    Console.Error.WriteLine($"Loaded {JArray.Parse(cached).Count} pages from cache.");
                return cached;
            }
        }

        // Cache miss or force refresh - fetch from API
        var allPages = new System.Collections.Concurrent.ConcurrentBag<WikiPageInfo>();
        var collector = new WikiPageCollector(_config, showProgress);
        
        if (showProgress)
            Console.Error.WriteLine($"Fetching wiki pages from '{rootPath}'...");
        
        await collector.CollectRecursive(rootPath, allPages, 0);
        
        if (showProgress)
            Console.Error.WriteLine($"Completed! Found {allPages.Count} pages.");
        
        // Format as tree-like output
        var output = allPages
            .OrderBy(p => p.Path)
            .Select(p => new
            {
                p.Path,
                p.Depth,
                indent = new string(' ', p.Depth * 2) + (p.Depth > 0 ? "├─ " : "") + p.Name
            })
            .ToList();

        var result = JsonHelper.Serialize(output);
        
        // Save to cache
        SaveCache(cachePath, result);
        if (showProgress)
            Console.Error.WriteLine($"Saved to cache (expires in 12 hours).");

        return result;
    }

    private class WikiPageCollector
    {
        private readonly DevopsConfig _config;
        private readonly bool _showProgress;
        private int _processedCount;

        public WikiPageCollector(DevopsConfig config, bool showProgress)
        {
            _config = config;
            _showProgress = showProgress;
        }

        public async Task CollectRecursive(
            string path,
            System.Collections.Concurrent.ConcurrentBag<WikiPageInfo> pages,
            int depth,
            int maxDepth = 10)
        {
            if (depth > maxDepth) return;

            try
            {
                var wikiId = _config.WikiIdentifier
                    ?? throw new InvalidOperationException("WikiIdentifier not configured in appsettings.json");

                var options = new RestClientOptions(_config.WikiBaseUrl)
                {
                    Authenticator = new HttpBasicAuthenticator("", _config.PersonalAccessToken)
                };
                var client = new RestClient(new HttpClient(), options);

                var request = new RestRequest($"/wiki/wikis/{wikiId}/pages", Method.Get);
                request.AddQueryParameter("api-version", _config.ApiVersion);
                request.AddQueryParameter("path", NormalizeWikiPath(path));
                request.AddQueryParameter("recursionLevel", "oneLevel");

                var response = await client.ExecuteAsync(request);
                if (!response.IsSuccessful) return;

                var json = JObject.Parse(response.Content ?? "{}");
                var pagePath = json["path"]?.ToString() ?? path;
                var pageName = Path.GetFileName(pagePath.TrimEnd('/'));
                if (string.IsNullOrEmpty(pageName)) pageName = pagePath;

                pages.Add(new WikiPageInfo { Path = pagePath, Name = pageName, Depth = depth });

                // Progress output
                var count = Interlocked.Increment(ref _processedCount);
                if (_showProgress && count % 10 == 0)
                    Console.Error.WriteLine($"Processed {count} pages...");

                // Get subpages and fetch them in parallel
                var subPages = json["subPages"]?.ToArray() ?? [];

                if (subPages.Length > 0)
                {
                    // Process subpages in parallel batches of 5
                    var batchSize = 5;
                    for (int i = 0; i < subPages.Length; i += batchSize)
                    {
                        var batch = subPages.Skip(i).Take(batchSize);
                        var tasks = batch
                            .Select(sub => sub["path"]?.ToString())
                            .Where(subPath => !string.IsNullOrEmpty(subPath))
                            .Select(subPath => CollectRecursive(subPath!, pages, depth + 1, maxDepth))
                            .ToList();

                        await Task.WhenAll(tasks);
                    }
                }
            }
            catch
            {
                // Skip pages that can't be read
            }
        }

        private static string NormalizeWikiPath(string path)
        {
            // Ensure path starts with / and uses forward slashes
            path = path.Replace("\\", "/");
            if (!path.StartsWith("/"))
                path = "/" + path;
            return path;
        }
    }

    private class WikiPageInfo
    {
        public string Path { get; set; } = "";
        public string Name { get; set; } = "";
        public int Depth { get; set; }
    }

    /// <summary>
    /// Search within wiki page content (local grep).
    /// Downloads pages and searches for term in content.
    /// Optimized with parallel downloads and progress output.
    /// </summary>
    public async Task<string> SearchWikiContent(string searchTerm, string? rootPath = null, int maxPages = 50, bool showProgress = true, bool forceRefresh = false)
    {
        // First get all pages (with progress and cache)
        if (showProgress)
            Console.Error.WriteLine($"Searching for '{searchTerm}' in wiki pages...");
        
        var pagesJson = await GetAllWikiPages(rootPath, showProgress, forceRefresh);
        var pages = JsonHelper.Deserialize<List<dynamic>>(pagesJson) ?? [];
        
        var matches = new System.Collections.Concurrent.ConcurrentBag<object>();
        var searchTermLower = searchTerm.ToLower();
        var pagesSearched = 0;
        
        // Take first maxPages and process in parallel batches
        var pagesToSearch = pages.Take(maxPages).ToList();
        var batchSize = 3; // Process 3 pages at a time (conservative to avoid rate limiting)

        if (showProgress)
            Console.Error.WriteLine($"Downloading and searching content from {pagesToSearch.Count} pages...");

        for (int i = 0; i < pagesToSearch.Count; i += batchSize)
        {
            var batch = pagesToSearch.Skip(i).Take(batchSize);
            var tasks = batch.Select(async page =>
            {
                try
                {
                    string path = page.Path?.ToString() ?? "";
                    if (string.IsNullOrEmpty(path)) return;

                    var contentJson = await GetWikiPageContent(path, includeContent: true);
                    var contentObj = JObject.Parse(contentJson);
                    var content = contentObj["content"]?.ToString() ?? "";
                    
                    var searched = Interlocked.Increment(ref pagesSearched);
                    if (showProgress && searched % 5 == 0)
                        Console.Error.WriteLine($"Searched {searched}/{pagesToSearch.Count} pages...");

                    if (content.ToLower().Contains(searchTermLower))
                    {
                        // Find matching lines with context
                        var lines = content.Split('\n');
                        var matchingLines = new List<string>();
                        
                        for (int j = 0; j < lines.Length; j++)
                        {
                            if (lines[j].ToLower().Contains(searchTermLower))
                            {
                                var lineNum = j + 1;
                                var preview = lines[j].Trim();
                                if (preview.Length > 100)
                                    preview = preview.Substring(0, 100) + "...";
                                matchingLines.Add($"L{lineNum}: {preview}");
                            }
                        }

                        matches.Add(new
                        {
                            path,
                            matchCount = matchingLines.Count,
                            matches = matchingLines.Take(5) // Limit to first 5 matches per page
                        });
                    }
                }
                catch
                {
                    // Skip pages that can't be read
                }
            }).ToList();

            await Task.WhenAll(tasks);
        }

        if (showProgress)
            Console.Error.WriteLine($"Search complete! Found {matches.Count} pages with matches.");

        return JsonHelper.Serialize(new
        {
            searchTerm,
            pagesSearched,
            pagesWithMatches = matches.Count,
            results = matches.OrderBy(m => ((dynamic)m).path).ToList()
        });
    }

    private static string NormalizeWikiPath(string path)
    {
        // Ensure path starts with / and uses forward slashes
        path = path.Replace("\\", "/");
        if (!path.StartsWith("/"))
            path = "/" + path;
        return path;
    }

    private RestClient GetWikiClient()
    {
        var options = new RestClientOptions(_config.WikiBaseUrl)
        {
            Authenticator = new HttpBasicAuthenticator("", _config.PersonalAccessToken)
        };
        return new RestClient(new HttpClient(), options);
    }

    // --- Wiki Cache Helpers ---

    private string GetCachePath(string wikiId, string rootPath)
    {
        var localAppData = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
        var cacheDir = Path.Combine(localAppData, "DevopsManager", "cache");
        Directory.CreateDirectory(cacheDir);
        
        // Create safe filename from rootPath
        var safePath = rootPath.Replace("/", "_").Replace("\\", "_").Trim('_');
        if (string.IsNullOrEmpty(safePath)) safePath = "root";
        
        return Path.Combine(cacheDir, $"wiki-tree-{wikiId}-{safePath}.json");
    }

    private string? TryLoadCache(string cachePath, int ttlMinutes = 720) // 12 hours
    {
        try
        {
            if (!File.Exists(cachePath))
                return null;

            var cacheContent = File.ReadAllText(cachePath);
            var cache = JObject.Parse(cacheContent);
            
            var timestamp = cache["timestamp"]?.ToObject<DateTime>();
            if (timestamp == null)
                return null;

            var age = DateTime.UtcNow - timestamp.Value;
            if (age.TotalMinutes > ttlMinutes)
            {
                // Cache expired
                File.Delete(cachePath);
                return null;
            }

            return cache["data"]?.ToString();
        }
        catch
        {
            // If anything goes wrong, just return null and fetch fresh
            return null;
        }
    }

    private void SaveCache(string cachePath, string data)
    {
        try
        {
            var cache = new
            {
                timestamp = DateTime.UtcNow,
                data = JToken.Parse(data)
            };

            File.WriteAllText(cachePath, JsonHelper.Serialize(cache));
        }
        catch
        {
            // If cache save fails, just continue (non-critical)
        }
    }

    // --- Get by ID (works for any work item type) ---

    public async Task<string> GetWorkItemById(int id)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitems/{id}", Method.Get);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$expand", "all");

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    public async Task<T?> GetWorkItemById<T>(int id)
        => JsonHelper.Deserialize<T>(await GetWorkItemById(id));

    // --- Private helpers ---

    private async Task<string> GetWorkItemsByType(string workItemType, int top, DateTime? afterDate)
    {
        var ids = await GetWorkItemIds(workItemType, top, afterDate);
        if (ids.Length == 0)
            return "[]";

        return await GetWorkItemsByIds(ids, "System.Id", "System.Title", "System.State");
    }

    private async Task<int[]> GetWorkItemIds(string workItemType, int top, DateTime? afterDate)
    {
        var client = GetClient();

        var request = new RestRequest("/wit/wiql", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddQueryParameter("$top", top.ToString());

        var dateFilter = afterDate.HasValue
            ? $" AND [System.CreatedDate] >= '{afterDate.Value:yyyy-MM-dd}'"
            : "";

        request.AddJsonBody(new
        {
            query = "SELECT [System.Id] " +
                    "FROM WorkItems " +
                    $"WHERE [System.WorkItemType] = '{workItemType.Replace("'", "''")}'{dateFilter} " +
                    "ORDER BY [System.Id] DESC"
        });

        var response = await ExecuteWithCheck(client, request);
        var ids = JsonHelper.GetValues(response.Content, "workItems[*].id");
        return ids.Select(id => id.Value<int>()).ToArray();
    }

    private async Task<string> CreateWorkItemRaw(string workItemType, List<object> patchFields)
    {
        var client = GetClient();

        var request = new RestRequest($"/wit/workitems/${workItemType}", Method.Post);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddHeader("Content-Type", "application/json-patch+json");
        request.AddJsonBody(patchFields);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    private async Task<string> UpdateWorkItem(int id, string? title = null,
        string? description = null, Priority? priority = null, string? state = null)
    {
        var fields = BuildPatchFields(title, description, state: state, priority: priority);
        return await UpdateWorkItemRaw(id, fields);
    }

    private async Task<string> UpdateWorkItemRaw(int id, List<object> patchFields)
    {
        if (patchFields.Count == 0)
            return "{}";

        var client = GetClient();

        var request = new RestRequest($"/wit/workitems/{id}", Method.Patch);
        request.AddQueryParameter("api-version", _config.ApiVersion);
        request.AddHeader("Content-Type", "application/json-patch+json");
        request.AddJsonBody(patchFields);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    private static List<object> BuildPatchFields(string? title = null, string? description = null,
        string? state = null, Priority? priority = null)
    {
        var fields = new List<object>();
        var op = title is not null ? "add" : "replace";

        if (title is not null)
            fields.Add(PatchOp(op, "/fields/System.Title", title));
        if (description is not null)
            fields.Add(PatchOp(op, "/fields/System.Description", description));
        if (state is not null)
            fields.Add(PatchOp(op, "/fields/System.State", state));
        if (priority.HasValue)
            fields.Add(PatchOp(op, "/fields/Microsoft.VSTS.Common.Priority", (int)priority.Value));

        return fields;
    }

    private static object PatchOp(string op, string path, object value)
        => new { op, path, value };

    private async Task<string> GetWorkItemsByIds(int[] ids, params string[] fields)
    {
        var client = GetClient();

        var idsParam = string.Join(",", ids);
        var fieldsParam = string.Join(",", fields);

        var request = new RestRequest("/wit/workitems", Method.Get);
        request.AddQueryParameter("ids", idsParam);
        request.AddQueryParameter("fields", fieldsParam);
        request.AddQueryParameter("api-version", _config.ApiVersion);

        var response = await ExecuteWithCheck(client, request);
        return JsonHelper.PrettyPrint(response.Content);
    }

    private static async Task<RestResponse> ExecuteWithCheck(RestClient client, RestRequest request)
    {
        var response = await client.ExecuteAsync(request);
        if (!response.IsSuccessful)
        {
            var body = string.IsNullOrWhiteSpace(response.Content)
                ? response.ErrorMessage ?? response.StatusDescription ?? "Unknown error"
                : response.Content;
            throw new HttpRequestException(
                $"API request failed ({(int)response.StatusCode} {response.StatusCode}): {body}");
        }
        return response;
    }

    private RestClient GetClient()
    {
        if (_client is null)
            Initialize();

        return _client!;
    }
}
