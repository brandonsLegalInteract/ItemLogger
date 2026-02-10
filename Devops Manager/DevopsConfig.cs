namespace Devops_Manager;

public class DevopsConfig
{
    public required string Organization { get; set; }
    public required string Project { get; set; }
    public required string PersonalAccessToken { get; set; }
    public string ApiVersion { get; set; } = "7.1";

    // Wiki can be in a different project
    public string? WikiProject { get; set; }
    public string? WikiIdentifier { get; set; }

    public string BaseUrl => $"https://dev.azure.com/{Organization}/{Project}/_apis";
    public string WikiBaseUrl => $"https://dev.azure.com/{Organization}/{WikiProject ?? Project}/_apis";
}
