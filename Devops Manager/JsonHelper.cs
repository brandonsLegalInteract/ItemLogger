using Newtonsoft.Json;
using Newtonsoft.Json.Linq;

namespace Devops_Manager;

public static class JsonHelper
{
    public static string PrettyPrint(string? json)
    {
        if (string.IsNullOrWhiteSpace(json))
            return string.Empty;

        var obj = JToken.Parse(json);
        return obj.ToString(Formatting.Indented);
    }

    public static T? Deserialize<T>(string? json)
    {
        if (string.IsNullOrWhiteSpace(json))
            return default;

        return JsonConvert.DeserializeObject<T>(json);
    }

    public static string Serialize(object obj, bool indented = true)
    {
        var formatting = indented ? Formatting.Indented : Formatting.None;
        return JsonConvert.SerializeObject(obj, formatting);
    }

    public static JToken? GetValue(string? json, string path)
    {
        if (string.IsNullOrWhiteSpace(json))
            return null;

        var token = JToken.Parse(json);
        return token.SelectToken(path);
    }

    public static List<JToken> GetValues(string? json, string path)
    {
        if (string.IsNullOrWhiteSpace(json))
            return [];

        var token = JToken.Parse(json);
        return [.. token.SelectTokens(path)];
    }
}
