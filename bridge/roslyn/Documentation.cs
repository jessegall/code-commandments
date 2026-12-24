using System.Collections;
using System.Text;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;

namespace CodeCommandments.Bridge;

/// <summary>What a C# doc comment says: the prose of its summary and remarks, and every other element as a tag.</summary>
internal sealed class Documentation(DocumentationCommentTriviaSyntax written)
{
    private static readonly HashSet<string> Described = ["summary", "remarks"];

    internal IEnumerable<(string Role, ICollection Said)> Facts() => [("description", Description()), ("tags", Tags())];

    private List<string> Description()
    {
        var prose = new StringBuilder();

        foreach (var part in written.Content.Where(part => part is not XmlElementSyntax element || Described.Contains(NameOf(element))))
        {
            prose.Append(part is XmlElementSyntax ? "\n\n" + Said(part) + "\n\n" : Said(part));
        }

        var lines = new List<string>();

        foreach (var line in prose.ToString().Split('\n').Select(line => line.Trim()))
        {
            if (line.Length > 0 || lines is [.., { Length: > 0 }])
            {
                lines.Add(line);
            }
        }

        return lines is [.., ""] ? lines[..^1] : lines;
    }

    private List<Dictionary<string, object>> Tags() => written.Content
        .Select(part => part switch
        {
            XmlElementSyntax element when !Described.Contains(NameOf(element)) => Tag(NameOf(element), element.StartTag.Attributes, OnOneLine(Inside(element))),
            XmlEmptyElementSyntax empty => Tag(empty.Name.LocalName.Text, empty.Attributes, ""),
            _ => null,
        })
        .OfType<Dictionary<string, object>>()
        .ToList();

    private static Dictionary<string, object> Tag(string name, SyntaxList<XmlAttributeSyntax> attributes, string text)
    {
        var facts = new[]
        {
            ("name", name),
            ("text", text),
            ("type", attributes.OfType<XmlCrefAttributeSyntax>().FirstOrDefault()?.Cref.ToString() ?? ""),
            ("subject", attributes.OfType<XmlNameAttributeSyntax>().FirstOrDefault()?.Identifier.ToString() ?? ""),
        };

        return facts.Where(fact => fact.Item2.Length > 0).ToDictionary(fact => fact.Item1, fact => (object)fact.Item2);
    }

    private static string NameOf(XmlElementSyntax element) => element.StartTag.Name.LocalName.Text;

    private static string Inside(XmlElementSyntax element) => string.Concat(element.Content.Select(Said));

    /// <summary>The words a part says: an example's code says none, and a reference says the name it points at.</summary>
    private static string Said(XmlNodeSyntax part) => part switch
    {
        XmlTextSyntax text => string.Concat(text.TextTokens.Select(token => token.IsKind(SyntaxKind.XmlTextLiteralNewLineToken) ? "\n" : token.ValueText)),
        XmlElementSyntax element when NameOf(element) == "code" => "",
        XmlElementSyntax element when NameOf(element) is "para" or "list" or "item" => "\n\n" + Inside(element) + "\n\n",
        XmlElementSyntax element => Inside(element),
        XmlEmptyElementSyntax { Name.LocalName.Text: "para" } => "\n\n",
        XmlEmptyElementSyntax { Name.LocalName.Text: "br" } => "\n",
        XmlEmptyElementSyntax empty => string.Concat(empty.Attributes.Select(Named)),
        _ => "",
    };

    private static string Named(XmlAttributeSyntax attribute) => attribute switch
    {
        XmlCrefAttributeSyntax reference => reference.Cref.ToString(),
        XmlNameAttributeSyntax name => name.Identifier.ToString(),
        XmlTextAttributeSyntax text => string.Concat(text.TextTokens.Select(token => token.ValueText)),
        _ => "",
    };

    private static string OnOneLine(string text) => string.Join(' ', text.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries));
}
