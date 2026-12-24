"""What a docstring says: its prose, the parts its Google, NumPy or Sphinx style tags, and the declarations it names."""

from __future__ import annotations

import ast
import glob
import inspect
import os
import re
from collections.abc import Callable
from dataclasses import dataclass, field

SECTIONS = {
    "args": "param", "arguments": "param", "parameters": "param", "params": "param", "other parameters": "param",
    "keyword args": "param", "keyword arguments": "param", "attributes": "attribute", "returns": "returns", "return": "returns",
    "yields": "yields", "yield": "yields", "raises": "raises", "methods": "methods", "example": "example", "examples": "example",
    "note": "note", "notes": "note", "see also": "see", "warning": "warning", "warnings": "warning", "todo": "todo", "references": "references",
}
FIELDS = {
    "param": "param", "parameter": "param", "arg": "param", "argument": "param", "key": "param", "keyword": "param",
    "return": "returns", "returns": "returns", "raises": "raises", "raise": "raises", "except": "raises", "exception": "raises",
    "var": "attribute", "ivar": "attribute", "cvar": "attribute", "yield": "yields", "yields": "yields",
}
UNDERLINE = re.compile(r"^-{3,}$")
FIELD = re.compile(r"^:([A-Za-z]\w*)([^:`]*):(?!`)\s*(.*)$")
DIRECTIVE = re.compile(r"^\.\. [\w-]+(?::[\w-]+)?::")
GOOGLE_ENTRY = re.compile(r"^(\*{0,2}\w+)(?:\s*\((.*?)\))?:(?:\s+(.*))?$")
NUMPY_ENTRY = re.compile(r"^(\*{0,2}\w+(?:, *\*{0,2}\w+)*)(?:\s*:\s*(.*))?$")
TYPE_FIRST = re.compile(r"^([\w.]+(?:\[.*?\])?(?: ?\| ?[\w.]+(?:\[.*?\])?)*)(?::(?:\s+(.*))?)?$")
CROSS_REFERENCE = re.compile(r":(?:py:)?(?:class|func|meth|attr|mod|obj|exc|data|const):`(?:[^`<]*<)?~?([A-Za-z_]\w*(?:\.\w+)+)(?:\(\))?>?`")


@dataclass
class Tag:
    """One tagged part of a docstring, as the contract writes it."""

    name: str
    type: str = ""
    subject: str = ""
    said: list[str] = field(default_factory=list)

    def wire(self) -> dict[str, str]:
        """The tag's facts, each part it lacks left out."""
        parts = {"name": self.name, "text": " ".join(line for line in self.said if line), "type": self.type, "subject": self.subject}
        return {key: value for key, value in parts.items() if value}


@dataclass(frozen=True)
class Docstring:
    """A docstring read: its lines of prose, a blank one between paragraphs, and its tagged parts."""

    description: list[str]
    tags: list[Tag]


def read(text: str) -> Docstring:
    """Reads a docstring: the prose is what stands before its first section or field, with directives and doctests left
    out of it."""
    lines = inspect.cleandoc(text).split("\n")
    description: list[str] = []
    tags: list[Tag] = []
    at = 0
    while at < len(lines):
        line = lines[at]
        section, heading = section_at(lines, at)
        if section is not None:
            held, at = block_under(lines, at + heading, numpy=heading == 2)
            tags.extend(section_tags(section, held, numpy=heading == 2))
        elif (written := FIELD.match(line)) is not None:
            held, at = indented(lines, at + 1)
            add_field(tags, written, [each.strip() for each in held])
        elif DIRECTIVE.match(line.strip()):
            _, at = indented(lines, at + 1, len(line) - len(line.lstrip()))
            description.append("")
        elif line.lstrip().startswith(">>>"):
            while at < len(lines) and lines[at].strip():
                at += 1
        else:
            if not tags:
                description.append(line.strip())
            at += 1
    return Docstring(trimmed(description), tags)


def trimmed(lines: list[str]) -> list[str]:
    """The lines with no blank one first or last."""
    start, end = 0, len(lines)
    while start < end and not lines[start]:
        start += 1
    while end > start and not lines[end - 1]:
        end -= 1
    return lines[start:end]


def section_at(lines: list[str], at: int) -> tuple[str | None, int]:
    """What section a line opens, a Google `Args:` or a NumPy `Parameters` over dashes, and how many lines its heading takes."""
    written = lines[at].rstrip()
    if at + 1 < len(lines) and UNDERLINE.match(lines[at + 1].strip()):
        return SECTIONS.get(written.lower()), 2
    # A Google section holds what is indented under it: a line of prose that ends in a colon opens none.
    under = next((line for line in lines[at + 1:] if line.strip()), "")
    if written.endswith(":") and (under.startswith((" ", "\t")) or under == ""):
        return SECTIONS.get(written[:-1].lower()), 1
    return None, 0


def block_under(lines: list[str], at: int, numpy: bool) -> tuple[list[str], int]:
    """The lines of a section from $at: a Google one ends where the indentation does, a NumPy one at the next heading."""
    if not numpy:
        return indented(lines, at)
    held: list[str] = []
    while at < len(lines) and section_at(lines, at)[0] is None:
        held.append(lines[at])
        at += 1
    return held, at


def indented(lines: list[str], at: int, than: int = 0) -> tuple[list[str], int]:
    """The lines from $at indented deeper than $than, blank ones between them too, and where they end."""
    held: list[str] = []
    while at < len(lines) and (not lines[at].strip() or len(lines[at]) - len(lines[at].lstrip()) > than):
        held.append(lines[at])
        at += 1
    return held, at


def section_tags(name: str, held: list[str], numpy: bool) -> list[Tag]:
    """The tags of one section: one for each entry of a section that lists names, and one for all of any other."""
    entries = entries_of(held)
    if name in ("param", "attribute"):
        return [named(name, entry, NUMPY_ENTRY if numpy else GOOGLE_ENTRY) for entry in entries]
    if name in ("returns", "yields") and entries:
        return [answer(name, entries, numpy)]
    if name == "raises":
        return [raised(entry) for entry in entries]
    return [Tag(name, said=[line.strip() for line in held if line.strip()])]


def entries_of(held: list[str]) -> list[list[str]]:
    """The entries of a section: each line at its own indentation, with the deeper lines that go on about it."""
    written = [line for line in held if line.strip()]
    base = min((len(line) - len(line.lstrip()) for line in written), default=0)
    entries: list[list[str]] = []
    for line in written:
        if len(line) - len(line.lstrip()) == base:
            entries.append([line.strip()])
        else:
            entries[-1].append(line.strip())
    return entries


def named(name: str, entry: list[str], form: re.Pattern[str]) -> Tag:
    """An entry about a name: `count (int): how many`, or NumPy's `count : int` with its words on the next lines."""
    found = form.match(entry[0])
    if found is None:
        return Tag(name, said=entry)
    said = [found[3] or ""] if form is GOOGLE_ENTRY else []
    return Tag(name, without_default(found[2] or ""), found[1].lstrip("*"), said + entry[1:])


def without_default(written: str) -> str:
    """The type an entry writes, without the note that it may be left out."""
    return re.sub(r",\s*(?:optional|default\b.*)$", "", written).strip()


def answer(name: str, entries: list[list[str]], numpy: bool) -> Tag:
    """What a call gives back: `int`, `int: the count`, or words that name no type."""
    first, more = entries[0][0], [*entries[0][1:], *(line for entry in entries[1:] for line in entry)]
    if numpy and (typed := re.match(r"^\w+ : (.+)$", first)):
        return Tag(name, typed[1], said=more)
    found = TYPE_FIRST.match(first)
    if found is None:
        return Tag(name, said=[first, *more])
    return Tag(name, found[1], said=[found[2] or "", *more])


def raised(entry: list[str]) -> Tag:
    """What a call throws: `KeyError: when it is gone`."""
    thrown, _, said = entry[0].partition(":")
    return Tag("raises", thrown.strip(), said=[said.strip(), *entry[1:]])


def add_field(tags: list[Tag], written: re.Match[str], more: list[str]) -> None:
    """Adds a Sphinx field. `:type count: int` and `:rtype: int` say more of a name or an answer another field is about."""
    name, about, said = written[1].lower(), written[2].split(), [written[3], *more]
    if name in ("type", "vartype", "rtype"):
        kind = {"type": "param", "vartype": "attribute"}.get(name, "returns")
        subject = about[-1] if about and kind != "returns" else ""
        known = next((tag for tag in tags if tag.name == kind and tag.subject == subject), None)
        if known is None:
            known = Tag(kind, subject=subject)
            tags.append(known)
        known.type = " ".join(line for line in said if line)
        return
    kind = FIELDS.get(name, name)
    if kind == "raises":
        tags.append(Tag(kind, " ".join(about), said=said))
    elif kind == "returns" and (known := next((tag for tag in tags if tag.name == kind), None)) is not None:
        known.said = said
    else:
        tags.append(Tag(kind, " ".join(about[:-1]), about[-1] if about else "", said))


def references(text: str) -> list[str]:
    """The dotted names a docstring's cross-references point at: `shop.cart.Cart` from :class:`~shop.cart.Cart` or
    :func:`total <shop.cart.total>`. A bare name is left out, which Sphinx resolves wherever it is told to look."""
    return list(dict.fromkeys(CROSS_REFERENCE.findall(text)))


@dataclass(frozen=True)
class Written:
    """The names one module's text writes: every one it binds anywhere, and those of its classes that stand on their own."""

    names: set[str]
    plain_classes: set[str]
    is_open: bool


def written_in(path: str) -> Written:
    """Reads what the module at $path binds. It is open when a name can come from elsewhere, through a star import or a
    module `__getattr__`, or when its text cannot be read."""
    try:
        with open(path, "rb") as file:
            tree = ast.parse(file.read())
    except (OSError, SyntaxError, ValueError):
        return Written(set(), set(), True)
    names: set[str] = set()
    plain: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            names.add(node.name)
        elif isinstance(node, ast.alias):
            names.add(node.asname or node.name.partition(".")[0])
        elif isinstance(node, ast.Name) and isinstance(node.ctx, ast.Store):
            names.add(node.id)
        elif isinstance(node, ast.Attribute) and isinstance(node.ctx, ast.Store):
            names.add(node.attr)
        elif isinstance(node, ast.TypeAlias if hasattr(ast, "TypeAlias") else ()):
            names.add(node.name.id)
        if isinstance(node, ast.ClassDef) and not node.bases and not node.keywords and not node.decorator_list:
            plain.add(node.name)
    return Written(names, plain, "*" in names or "__getattr__" in names)


class References:
    """Finds what docstrings point at among the modules of the project, which $modules names with the file of each."""

    def __init__(self, modules: Callable[[], dict[str, str]]) -> None:
        self.modules = modules
        self.paths: dict[str, str] | None = None
        self.texts: dict[str, Written] = {}

    def of(self, text: str) -> list[dict[str, object]]:
        """The contract's reference for each name a docstring points at."""
        return [{"text": dotted, **self.found(dotted)} for dotted in references(text)]

    def found(self, dotted: str) -> dict[str, object]:
        """Where a dotted name leads: the declaration or module it names, nothing in a module the project owns, or
        out of the project, where nothing here can check it."""
        if self.paths is None:
            self.paths = self.modules()
        parts = dotted.split(".")
        if any(name == dotted or name.startswith(dotted + ".") for name in self.paths):
            return {"symbol": dotted}
        for count in range(len(parts) - 1, 0, -1):
            module = ".".join(parts[:count])
            if module in self.paths:
                return self.in_module(self.paths[module], dotted, parts[count:])
            inside = next(((name, path) for name, path in self.paths.items() if name.startswith(module + ".")), None)
            if inside is not None:
                return self.in_folder(folder_above(inside[1], inside[0].count(".") + 1 - count), parts[count])
        return {"ownedHere": False}

    def in_module(self, path: str, dotted: str, rest: list[str]) -> dict[str, object]:
        """What a module writes under the name $rest starts with, and under the member after it."""
        if path not in self.texts:
            self.texts[path] = written_in(path)
        written = self.texts[path]
        if all(part in written.names for part in rest):
            return {"symbol": dotted}
        if written.is_open or rest[0] in written.names and rest[0] not in written.plain_classes:
            return {"blind": True}
        if rest[0] not in written.names and os.path.basename(path) == "__init__.py":
            return self.in_folder(os.path.dirname(path), rest[0])
        return {"ownedHere": True}

    def in_folder(self, folder: str, name: str) -> dict[str, object]:
        """A module of a package this run did not read, or one the package does not have."""
        unread = os.path.exists(os.path.join(folder, name)) or glob.glob(os.path.join(glob.escape(folder), name + ".*"))
        return {"blind": True} if unread else {"ownedHere": True}


def folder_above(path: str, count: int) -> str:
    """The folder of the package a module's file lies $count names under."""
    folder = os.path.dirname(path) if os.path.basename(path) == "__init__.py" else path
    for _ in range(count):
        folder = os.path.dirname(folder)
    return folder
