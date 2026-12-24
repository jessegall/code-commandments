using Microsoft.EntityFrameworkCore;

namespace Shop.Pricing;

public sealed class PrintedLabel {}

// A price label is looked up by its shelf, and a product on no shelf is looked up on shelf zero, so a shelf edge
// prints another product's price.
public sealed class Labels(DbSet<PrintedLabel> labels)
{
    // @sin InventedDefault
    public string For(int? shelf) => On(shelf ?? 0);

    // @righteous InventedDefault
    public string Required(int? shelf)
    {
        if (shelf is null)
        {
            throw new KeyNotFoundException();
        }

        return On(shelf.Value);
    }

    private string On(int shelf) => labels.Find(shelf);
}
