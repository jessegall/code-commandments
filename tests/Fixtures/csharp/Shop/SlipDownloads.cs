using System.Net.Http;

namespace Shop;

public sealed class SlipDownloads(HttpClient printer)
{
    public async Task<Dictionary<int, string>> Texts(IEnumerable<int> numbers)
    {
        var texts = new Dictionary<int, string>();
        foreach (var number in numbers)
        {
            // @sin UncheckedReply
            texts[number] = await (await printer.PostAsync($"slips/{number}", null)).Content.ReadAsStringAsync();
        }

        return texts;
    }

    public async Task<HttpResponseMessage> Reply(int number)
    {
        // @righteous UncheckedReply
        var reply = await printer.GetAsync($"slips/{number}");

        return reply;
    }
}
