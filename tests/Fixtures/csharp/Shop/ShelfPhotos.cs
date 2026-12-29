using System.IO;
using System.Net.Http;

namespace Shop;

public static class ShelfPhotos
{
    public static async Task Save(HttpClient camera, HttpRequestMessage shot, string path)
    {
        // @sin UncheckedReply
        using var answered = await camera.SendAsync(shot, HttpCompletionOption.ResponseHeadersRead);
        await using var file = File.Create(path);
        await answered.Content.CopyToAsync(file);
    }
}
