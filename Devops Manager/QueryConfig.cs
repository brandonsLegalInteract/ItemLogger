namespace Devops_Manager;

public class SavedQuery
{
    public string Name { get; set; } = string.Empty;
    public string Wiql { get; set; } = string.Empty;
    public string? Description { get; set; }
}

public class QueryStore
{
    public List<SavedQuery> Queries { get; set; } = [];

    private static readonly string FilePath = Path.Combine(
        AppContext.BaseDirectory, "queries.json");

    public static QueryStore Load()
    {
        if (!File.Exists(FilePath))
            return new QueryStore();

        var json = File.ReadAllText(FilePath);
        return JsonHelper.Deserialize<QueryStore>(json) ?? new QueryStore();
    }

    public void Save()
    {
        var json = JsonHelper.Serialize(this);
        File.WriteAllText(FilePath, json);
    }

    public void Add(string name, string wiql, string? description = null)
    {
        var existing = Queries.FirstOrDefault(q => q.Name.Equals(name, StringComparison.OrdinalIgnoreCase));
        if (existing != null)
            Queries.Remove(existing);

        Queries.Add(new SavedQuery { Name = name, Wiql = wiql, Description = description });
        Save();
    }

    public SavedQuery? Get(string name)
        => Queries.FirstOrDefault(q => q.Name.Equals(name, StringComparison.OrdinalIgnoreCase));

    public bool Delete(string name)
    {
        var existing = Queries.FirstOrDefault(q => q.Name.Equals(name, StringComparison.OrdinalIgnoreCase));
        if (existing == null)
            return false;

        Queries.Remove(existing);
        Save();
        return true;
    }
}
