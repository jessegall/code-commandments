using System.Net.Http;
using System.Net.Http.Json;

namespace Shop;

public sealed record CourierQuote(string Courier, int Cents);

public sealed class QuoteRefused(string message) : Exception(message)
{
    public static QuoteRefused WithStatus(int status) => new($"The courier answered {status}");
}

public sealed class CourierQuotes(HttpClient courier)
{
    public async Task<CourierQuote?> Ask(string parcel)
    {
        // @sin UncheckedReply
        var reply = await courier.GetAsync($"quote/{parcel}");

        return await reply.Content.ReadFromJsonAsync<CourierQuote>();
    }

    // @fixed UncheckedReply
    public async Task<string> AskChecked(string parcel)
    {
        var reply = await courier.GetAsync($"quote/{parcel}");
        if (!reply.IsSuccessStatusCode)
        {
            throw QuoteRefused.WithStatus((int)reply.StatusCode);
        }

        return await reply.Content.ReadAsStringAsync();
    }
}
