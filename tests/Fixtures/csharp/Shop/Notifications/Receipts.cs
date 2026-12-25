using Microsoft.EntityFrameworkCore;

namespace Shop.Notifications;

public sealed class ReceiptAddress {}

// A receipt goes to the customer's address. A receipt with no customer is sent to customer zero, whom nobody
// entered.
public sealed class Receipts(DbSet<ReceiptAddress> addresses, Action<string, string> mail)
{
    public void Send(int? customer, string body)
    {
        // @sin InventedDefault
        mail(addresses.Find(customer ?? 0), body);
    }

    public void SendIfAddressed(int? customer, string body)
    {
        if (customer is null)
        {
            return;
        }

        // @fixed InventedDefault
        mail(addresses.Find(customer.Value), body);
    }

    public void SendIn(string? currency, string body)
    {
        // @righteous InventedDefault
        mail(body, currency ?? "EUR");
    }
}
