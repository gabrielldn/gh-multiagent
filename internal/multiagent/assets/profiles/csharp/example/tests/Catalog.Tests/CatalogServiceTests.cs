using Catalog;
using Xunit;

namespace Catalog.Tests;

public sealed class CatalogServiceTests
{
    [Fact]
    public void SummarizeTrailMentionsCheckpoints()
    {
        var service = new CatalogService();

        Assert.Equal(
            "extension-trail requires 3 checkpoints",
            service.SummarizeTrail("extension-trail", 3)
        );
    }
}
