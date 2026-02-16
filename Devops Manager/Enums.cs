namespace Devops_Manager;

public enum BugSeverity
{
    Critical,
    High,
    Medium,
    Low
}

public enum Priority
{
    One = 1,
    Two = 2,
    Three = 3,
    Four = 4
}

public static class EnumExtensions
{
    public static string ToApiString(this BugSeverity severity) => severity switch
    {
        BugSeverity.Critical => "1 - Critical",
        BugSeverity.High => "2 - High",
        BugSeverity.Medium => "3 - Medium",
        BugSeverity.Low => "4 - Low",
        _ => throw new ArgumentOutOfRangeException(nameof(severity))
    };
}
