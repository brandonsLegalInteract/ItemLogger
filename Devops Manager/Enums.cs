namespace Devops_Manager;

public enum WorkItemType
{
    Bug,
    Epic,
    Feature,
    Implementation,
    Issue,
    ServiceRequest,
    Task,
    TestCase,
    TestPlan,
    TestSuite,
    UserStory
}

public enum WorkItemState
{
    New,
    RequiresMoreInfo,
    Removed,
    RequirementsGathering,
    RgBacklog,
    DevApproved,
    Active,
    ReadyForDev,
    DevToDo,
    DevInProgress,
    CodeReview,
    OnHold,
    Reactivated,
    AwsOnDev,
    SignedOffOnDev,
    AwsOnUat,
    SignedOffOnUat,
    AwsOnProd,
    SignedOffOnProd,
    AwsOnClientSite,
    Envisioning,
    InProgress,
    BusinessApproved,
    ReadyForQa,
    QaInProgress,
    ReadyToDeployToTestProd,
    ReadyToDeployToUat,
    QaPassed,
    Resolved,
    Closed
}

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
    public static string ToApiString(this WorkItemType type) => type switch
    {
        WorkItemType.Bug => "Bug",
        WorkItemType.Epic => "Epic",
        WorkItemType.Feature => "Feature",
        WorkItemType.Implementation => "Implementation",
        WorkItemType.Issue => "Issue",
        WorkItemType.ServiceRequest => "Service Request",
        WorkItemType.Task => "Task",
        WorkItemType.TestCase => "Test Case",
        WorkItemType.TestPlan => "Test Plan",
        WorkItemType.TestSuite => "Test Suite",
        WorkItemType.UserStory => "User Story",
        _ => throw new ArgumentOutOfRangeException(nameof(type))
    };

    public static string ToApiString(this WorkItemState state) => state switch
    {
        WorkItemState.New => "New",
        WorkItemState.RequiresMoreInfo => "Requires More Info",
        WorkItemState.Removed => "Removed",
        WorkItemState.RequirementsGathering => "Requirements Gathering",
        WorkItemState.RgBacklog => "RG Backlog",
        WorkItemState.DevApproved => "Dev Approved",
        WorkItemState.Active => "Active",
        WorkItemState.ReadyForDev => "Ready for Dev",
        WorkItemState.DevToDo => "Dev To Do",
        WorkItemState.DevInProgress => "Dev In Progress",
        WorkItemState.CodeReview => "Code Review",
        WorkItemState.OnHold => "On Hold",
        WorkItemState.Reactivated => "Reactivated",
        WorkItemState.AwsOnDev => "AWS (on Dev)",
        WorkItemState.SignedOffOnDev => "Signed off on Dev",
        WorkItemState.AwsOnUat => "AWS (on UAT)",
        WorkItemState.SignedOffOnUat => "Signed off on UAT",
        WorkItemState.AwsOnProd => "AWS (on Prod)",
        WorkItemState.SignedOffOnProd => "Signed off on Prod",
        WorkItemState.AwsOnClientSite => "AWS (on Client Site)",
        WorkItemState.Envisioning => "Envisioning",
        WorkItemState.InProgress => "In Progress",
        WorkItemState.BusinessApproved => "Business Approved",
        WorkItemState.ReadyForQa => "Ready For QA",
        WorkItemState.QaInProgress => "QA In Progress",
        WorkItemState.ReadyToDeployToTestProd => "Ready to Deploy to Test/Prod",
        WorkItemState.ReadyToDeployToUat => "Ready to Deploy to UAT",
        WorkItemState.QaPassed => "QA Passed",
        WorkItemState.Resolved => "Resolved",
        WorkItemState.Closed => "Closed",
        _ => throw new ArgumentOutOfRangeException(nameof(state))
    };

    public static string ToApiString(this BugSeverity severity) => severity switch
    {
        BugSeverity.Critical => "1 - Critical",
        BugSeverity.High => "2 - High",
        BugSeverity.Medium => "3 - Medium",
        BugSeverity.Low => "4 - Low",
        _ => throw new ArgumentOutOfRangeException(nameof(severity))
    };
}
