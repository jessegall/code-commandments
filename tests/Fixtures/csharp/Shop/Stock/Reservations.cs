using Microsoft.EntityFrameworkCore;

namespace Shop.Stock;

public sealed class HeldStock {}

// A reservation reports what is held for an order. An order nobody numbered is looked up as order zero, and
// whatever is held there is reported as its own.
public sealed class Reservations(DbSet<HeldStock> stock, Action<string> report)
{
    public void Report(string sku, int? order)
    {
        // @sin InventedDefault
        var held = stock.Find(order == null ? 0 : order.Value);

        report($"{sku}: {held}");
    }
}
