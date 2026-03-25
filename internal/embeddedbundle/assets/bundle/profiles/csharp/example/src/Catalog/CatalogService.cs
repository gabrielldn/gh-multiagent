namespace Catalog;

public sealed class CatalogService
{
    public string SummarizeTrail(string trailName, int checkpointCount)
    {
        return $"{trailName} requires {checkpointCount} checkpoints";
    }
}
