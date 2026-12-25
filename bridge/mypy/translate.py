"""A Python module translated into the version 5 generic tree (contract/CONTRACT.md): one neutral kind per operation,
its parts under named roles, its facts, and byte spans into the file. Compiler facts (refers, a call of a class as a
construction, resolved types) come from mypy and are left out when mypy did not check the module."""

from __future__ import annotations

import ast
import bisect
import io
import re
import tokenize
from contextlib import contextmanager
from dataclasses import dataclass, field

import docstrings
from session import Named, ResolvedType

COMPARISONS = {
    ast.Eq: "equal", ast.NotEq: "not-equal", ast.Lt: "less", ast.LtE: "less-or-equal", ast.Gt: "greater",
    ast.GtE: "greater-or-equal", ast.Is: "identical", ast.IsNot: "not-identical", ast.In: "in", ast.NotIn: "not-in",
}
BINARIES = {
    ast.Add: "add", ast.Sub: "subtract", ast.Mult: "multiply", ast.Div: "divide", ast.FloorDiv: "divide",
    ast.Mod: "modulo", ast.Pow: "power", ast.LShift: "shift-left", ast.RShift: "shift-right", ast.BitOr: "bit-or",
    ast.BitAnd: "bit-and", ast.BitXor: "bit-xor", ast.MatMult: "multiply",
}
UNARIES = {ast.Not: "not", ast.USub: "negate", ast.UAdd: "plus", ast.Invert: "bit-not"}

def forward_reference(written: str) -> ast.expr | None:
    try:
        return ast.parse(written.strip(), mode="eval").body
    except SyntaxError:
        return None


@dataclass
class Scope:
    """The names a function, lambda or comprehension binds while its body is written: the binding of each parameter
    or loop target by name, the names its body assigns, and the names it declares global."""

    bindings: dict[str, "Node"]
    assigned: set[str]
    globals: set[str]


COMPREHENSIONS = {ast.ListComp: "list", ast.SetComp: "set", ast.GeneratorExp: "generator", ast.DictComp: "map"}
FUNCTIONS = (ast.FunctionDef, ast.AsyncFunctionDef)
SCOPES = (*FUNCTIONS, ast.Lambda, ast.ClassDef)


@dataclass
class Node:
    """One node of the tree before it is numbered: kind, byte span, facts, owned parts and links to other nodes."""

    kind: str
    start: int
    end: int
    facts: dict[str, object] = field(default_factory=dict)
    parts: dict[str, Node | list[Node]] = field(default_factory=dict)
    links: dict[str, Node | list[Node]] = field(default_factory=dict)
    id: int = -1

    def children(self) -> list[Node]:
        held = [child for value in self.parts.values() for child in (value if isinstance(value, list) else [value])]
        return sorted(held, key=lambda child: (child.start, -child.end))


class Translator:
    """Translates one parsed module. `resolve` names what a dotted name refers to (None when mypy did not run),
    `types` is mypy's type of each expression by its byte span, and `targets` the declaration each call binds to."""

    def __init__(self, source: bytes, module: str, resolve, types: dict[tuple[int, int], ResolvedType],
                 targets: dict[tuple[int, int], dict[str, str]] | None = None, names: dict[tuple[int, int], str] | None = None,
                 obligations: dict[str, list[dict[str, str]]] | None = None, enum_members: dict[str, list[str]] | None = None,
                 module_paths: dict[str, str] | None = None, constants: dict[tuple[int, int], dict[str, object]] | None = None,
                 instance_field_classes: frozenset[str] = frozenset(), references: docstrings.References | None = None) -> None:
        self.source = source
        self.obligations = obligations or {}
        self.enum_members = enum_members or {}
        self.module_paths = module_paths or {}
        self.constants = constants or {}
        self.instance_field_classes = instance_field_classes
        self.references = references
        self.classes: list[str] = []
        self.targets = targets or {}
        self.names = names or {}
        self.module = module
        self.resolve = resolve
        self.types = types
        self.scopes: list[Scope] = []
        self.joined: set[tuple[int, int]] = set()
        self.table: list[dict[str, object]] = []
        self.instance_fields: dict[tuple[int, int], str] = {}
        self.instance_members: list[Node] = []
        self.starts = [0, *(at + 1 for at, byte in enumerate(source) if byte == 0x0A)]
        self.modules: set[str] = set()
        self.docstrings: list[tuple[ast.Constant, Node]] = []

    # Positions ----------------------------------------------------------------------------------------------------

    def at(self, line: int, column: int) -> int:
        return self.starts[line - 1] + column

    def span(self, node: ast.AST) -> tuple[int, int]:
        return self.at(node.lineno, node.col_offset), self.at(node.end_lineno, node.end_col_offset)

    def text(self, start: int, end: int) -> str:
        return self.source[start:end].decode(errors="replace")

    def line(self, offset: int) -> int:
        return bisect.bisect_right(self.starts, offset)

    def named_at(self, name: str, low: int, high: int) -> tuple[int, int]:
        """Where `name` is written as a whole word between `low` and `high`."""
        found = re.search(rb"(?<![\w.])" + re.escape(name.encode()) + rb"(?!\w)", self.source[low:high])
        start = low + found.start() if found else low
        return start, start + len(name.encode())

    def new(self, kind: str, start: int, end: int, **facts: object) -> Node:
        return Node(kind, start, end, {key: value for key, value in facts.items() if value is not None and value is not False})

    def of(self, kind: str, node: ast.AST, **facts: object) -> Node:
        start, end = self.span(node)
        return self.new(kind, start, end, **facts)

    # The module ---------------------------------------------------------------------------------------------------

    def file(self, tree: ast.Module) -> Node:
        whole = len(self.source)
        module = self.new("module", 0, whole, name=self.module or None)
        imports, declarations, statements = [], [], []
        for statement in tree.body:
            if isinstance(statement, (ast.Import, ast.ImportFrom)):
                imports.extend(self.imports(statement))
            elif isinstance(statement, (*FUNCTIONS, ast.ClassDef, ast.TypeAlias)):
                declarations.append(self.statement(statement, [], None))
            else:
                statements.append(self.statement(statement, [], None))
        module.parts = {role: held for role, held in (("imports", imports), ("declarations", declarations), ("statements", statements)) if held}
        self.document(tree, module)
        root = self.new("file", 0, whole)
        root.parts = {"modules": [module]}
        return root

    def document(self, owner: ast.AST, node: Node) -> None:
        body = getattr(owner, "body", None)
        if body and isinstance(body[0], ast.Expr) and isinstance(body[0].value, ast.Constant) and isinstance(body[0].value.value, str):
            self.docstrings.append((body[0].value, node))

    # Statements ---------------------------------------------------------------------------------------------------

    def block(self, statements: list[ast.stmt], scope: list[str], owner: str | None) -> Node:
        held = [self.statement(statement, scope, owner) for statement in statements]
        node = self.new("block", held[0].start, held[-1].end)
        node.parts = {"statements": held}
        return node

    def statement(self, statement: ast.stmt, scope: list[str], owner: str | None) -> Node:
        handler = getattr(self, "stmt_" + type(statement).__name__, None)
        if handler is not None:
            return handler(statement, scope, owner)
        return self.unsupported(statement)

    def unsupported(self, written: ast.AST) -> Node:
        """A construct version 5 has no kind for: its sub-expressions are still read, as its parts."""
        node = self.of("unsupported", written, construct=type(written).__name__.lower())
        node.parts = {"parts": [self.expression(child) for child in ast.iter_child_nodes(written) if isinstance(child, ast.expr)]}
        return node

    def stmt_Expr(self, statement: ast.Expr, scope, owner) -> Node:
        node = self.of("expression-statement", statement)
        node.parts = {"expression": self.expression(statement.value)}
        return node

    def stmt_Delete(self, statement: ast.Delete, scope, owner) -> Node:
        """`del a[k]`: a delete of the target; `del a[k], b` is a block of one delete statement per target."""
        statements = []
        for target in statement.targets:
            removed = self.of("unary", target, operator="delete")
            removed.parts = {"operand": self.expression(target)}
            each = self.of("expression-statement", target if len(statement.targets) > 1 else statement)
            each.parts = {"expression": removed}
            statements.append(each)
        if len(statements) == 1:
            return statements[0]
        node = self.of("block", statement)
        node.parts = {"statements": statements}
        return node

    def stmt_Pass(self, statement, scope, owner) -> Node:
        return self.of("no-op", statement)

    def stmt_Break(self, statement, scope, owner) -> Node:
        return self.of("break", statement)

    def stmt_Continue(self, statement, scope, owner) -> Node:
        return self.of("continue", statement)

    def stmt_Return(self, statement: ast.Return, scope, owner) -> Node:
        node = self.of("return", statement)
        node.parts = {"values": [self.expression(statement.value)] if statement.value is not None else []}
        return node

    def stmt_Raise(self, statement: ast.Raise, scope, owner) -> Node:
        node = self.of("throw", statement)
        if statement.exc is not None:
            node.parts["value"] = self.expression(statement.exc)
        if statement.cause is not None:
            node.parts["cause"] = self.expression(statement.cause)
        return node

    def stmt_Assign(self, statement: ast.Assign, scope, owner) -> Node:
        if owner == "class":
            return shared(self.field(statement, statement.targets, None, statement.value, scope, self.attribute(statement, statement.targets, None)), True)
        values = [self.expression(statement.value)]
        return self.assigned(statement, self.new("assignment", *self.span(statement), mode="assign"),
                             [self.assignment_target(target) for target in statement.targets], values)

    def attribute(self, statement: ast.stmt, targets: list[ast.expr], annotation: ast.expr | None) -> Node:
        written = annotation.value if isinstance(annotation, ast.Subscript) else annotation
        final = written is not None and self.refers(written) == "typing.Final"
        capitals = all(isinstance(target, ast.Name) and target.id.isupper() for target in targets)
        return self.of("constant" if final or capitals else "field", statement)

    def stmt_AnnAssign(self, statement: ast.AnnAssign, scope, owner) -> Node:
        if owner == "class":
            class_variable = self.refers(statement.annotation.value if isinstance(statement.annotation, ast.Subscript) else statement.annotation) == "typing.ClassVar"
            class_value = statement.value is not None and bool(self.classes) and self.classes[-1] not in self.instance_field_classes
            return shared(self.field(statement, [statement.target], statement.annotation, statement.value, scope,
                                     self.attribute(statement, [statement.target], statement.annotation)), class_variable or class_value)
        if isinstance(statement.target, ast.Name):
            return self.field(statement, [statement.target], statement.annotation, statement.value, scope,
                              self.of("variable", statement, form="annotated"))
        values = [self.expression(statement.value)] if statement.value is not None else []
        return self.assigned(statement, self.new("assignment", *self.span(statement), mode="assign"), [self.expression(statement.target)], values)

    def stmt_AugAssign(self, statement: ast.AugAssign, scope, owner) -> Node:
        assignment = self.new("assignment", *self.span(statement), mode="compound", operator=BINARIES[type(statement.op)])
        return self.assigned(statement, assignment, [self.expression(statement.target)], [self.expression(statement.value)])

    def assigned(self, statement: ast.stmt, assignment: Node, targets: list[Node], values: list[Node]) -> Node:
        assignment.parts = {"targets": targets, "values": values}
        node = self.of("expression-statement", statement)
        node.parts = {"expression": assignment}
        return node

    def field(self, statement: ast.stmt, targets: list[ast.expr], annotation: ast.expr | None, value: ast.expr | None,
              scope: list[str], node: Node | None = None) -> Node:
        node = node or self.of("field", statement)
        declarators = []
        for target in targets:
            start, end = self.span(target)
            declarator = self.new("declarator", start, self.span(value)[1] if value is not None else end)
            binding = self.written_binding(target)
            if isinstance(target, ast.Name):
                binding.facts["symbol"] = ".".join([self.module, *scope, target.id])
            declarator.parts = {"binding": binding}
            if value is not None:
                declarator.parts["initializer"] = self.expression(value)
            declarators.append(declarator)
        node.parts = {"declarators": declarators}
        if annotation is not None:
            node.parts["declaredType"] = self.type(annotation)
        return node

    def stmt_If(self, statement: ast.If, scope, owner) -> Node:
        node = self.of("if", statement)
        node.parts = {"condition": self.expression(statement.test), "then": self.block(statement.body, scope, owner)}
        if statement.orelse:
            first = statement.orelse[0]
            elif_ = len(statement.orelse) == 1 and isinstance(first, ast.If) and self.source.startswith(b"elif", self.span(first)[0])
            node.parts["else"] = self.statement(first, scope, owner) if elif_ else self.block(statement.orelse, scope, owner)
        return node

    def stmt_For(self, statement: ast.For, scope, owner, asynchronous: bool = False) -> Node:
        node = self.of("loop", statement, form="for-each", **{"async": asynchronous})
        node.parts = {"bindings": self.bindings(statement.target), "iterable": self.expression(statement.iter),
                      "body": self.block(statement.body, scope, owner)}
        if statement.orelse:
            node.parts["normalCompletion"] = self.block(statement.orelse, scope, owner)
        return node

    def stmt_AsyncFor(self, statement, scope, owner) -> Node:
        return self.stmt_For(statement, scope, owner, asynchronous=True)

    def stmt_While(self, statement: ast.While, scope, owner) -> Node:
        node = self.of("loop", statement, form="while")
        node.parts = {"condition": self.expression(statement.test), "body": self.block(statement.body, scope, owner)}
        if statement.orelse:
            node.parts["normalCompletion"] = self.block(statement.orelse, scope, owner)
        return node

    def stmt_With(self, statement: ast.With, scope, owner, asynchronous: bool = False) -> Node:
        node = self.of("resource-scope", statement, form="with", **{"async": asynchronous})
        resources = []
        for item in statement.items:
            acquired = self.expression(item.context_expr)
            if item.optional_vars is None:
                resources.append(acquired)
                continue
            declarator = self.new("declarator", acquired.start, self.span(item.optional_vars)[1])
            declarator.parts = {"binding": self.written_binding(item.optional_vars), "initializer": acquired}
            resources.append(declarator)
        node.parts = {"resources": resources, "body": self.block(statement.body, scope, owner)}
        return node

    def stmt_AsyncWith(self, statement, scope, owner) -> Node:
        return self.stmt_With(statement, scope, owner, asynchronous=True)

    def stmt_Try(self, statement: ast.Try, scope, owner, group: bool = False) -> Node:
        node = self.of("try", statement)
        node.parts = {"body": self.block(statement.body, scope, owner),
                      "handlers": [self.handler(handler, scope, owner, group) for handler in statement.handlers]}
        if statement.orelse:
            node.parts["normalCompletion"] = self.block(statement.orelse, scope, owner)
        if statement.finalbody:
            node.parts["finally"] = self.block(statement.finalbody, scope, owner)
        return node

    def stmt_TryStar(self, statement, scope, owner) -> Node:
        return self.stmt_Try(statement, scope, owner, group=True)

    def handler(self, handler: ast.ExceptHandler, scope, owner, group: bool) -> Node:
        node = self.of("handler", handler, catchForm="typed" if handler.type is not None else "catch-all", group=group)
        if handler.type is not None:
            caught = handler.type.elts if isinstance(handler.type, ast.Tuple) else [handler.type]
            node.parts["caughtTypes"] = [self.type(each) for each in caught]
        if handler.name is not None:
            after = self.span(handler.type)[1] if handler.type is not None else node.start
            start, end = self.named_at(handler.name, after, self.span(handler.body[0])[0])
            node.parts["binding"] = self.new("binding", start, end, name=handler.name)
        node.parts["body"] = self.block(handler.body, scope, owner)
        return node

    def stmt_Global(self, statement: ast.Global, scope, owner, form: str = "global") -> Node:
        node = self.of("scope-declaration", statement, form=form)
        start, end = self.span(statement)
        cursor, bindings = start + len(form), []
        for name in statement.names:
            low, high = self.named_at(name, cursor, end)
            bindings.append(self.new("binding", low, high, name=name))
            cursor = high
        node.parts = {"bindings": bindings}
        return node

    def stmt_Nonlocal(self, statement, scope, owner) -> Node:
        return self.stmt_Global(statement, scope, owner, form="nonlocal")

    def stmt_Import(self, statement, scope, owner) -> Node:
        found = self.imports(statement)
        if len(found) == 1:
            return found[0]
        node = self.of("block", statement)
        node.parts = {"statements": found}
        return node

    stmt_ImportFrom = stmt_Import

    def stmt_FunctionDef(self, statement, scope, owner) -> Node:
        return self.function(statement, scope, owner)

    stmt_AsyncFunctionDef = stmt_FunctionDef

    def stmt_ClassDef(self, statement: ast.ClassDef, scope, owner) -> Node:
        start = self.decorated(statement)
        symbol = ".".join([self.module, *scope, statement.name])
        members = self.enum_members.get(symbol)
        protocol = any(self.refers(base.value if isinstance(base, ast.Subscript) else base) == "typing.Protocol" for base in statement.bases)
        node = self.new("type", start, self.span(statement)[1], name=statement.name, symbol=symbol,
                        form="enum" if members is not None else "interface" if protocol else "class")
        inner = [*scope, statement.name]
        node.parts = {}
        if statement.bases:
            node.parts["bases"] = [self.base(base) for base in statement.bases]
        if statement.decorator_list:
            node.parts["attributes"] = [self.annotation(each) for each in statement.decorator_list]
        if statement.type_params:
            node.parts["typeParameters"] = self.type_parameters(statement.type_params)
        declared_here, members_here = self.instance_fields, self.instance_members
        self.instance_fields, self.instance_members = instance_fields(statement, symbol), []
        self.classes.append(symbol)
        node.parts["writtenMembers"] = [self.enum_case(each, symbol) if self.declares_case(each, members) else self.statement(each, inner, "class")
                                        for each in statement.body]
        self.classes.pop()
        if self.instance_members:
            node.links["implicitMembers"] = self.instance_members
        self.instance_fields, self.instance_members = declared_here, members_here
        self.document(statement, node)
        return node

    @staticmethod
    def declares_case(statement: ast.stmt, members: list[str] | None) -> bool:
        """Whether a statement of an enum's body declares one of its members: `NAME = value`, as mypy counts them."""
        return (members is not None and isinstance(statement, (ast.Assign, ast.AnnAssign))
                and len(targets := statement.targets if isinstance(statement, ast.Assign) else [statement.target]) == 1
                and isinstance(targets[0], ast.Name) and targets[0].id in members)

    def enum_case(self, statement: ast.Assign | ast.AnnAssign, owner: str) -> Node:
        name = (statement.targets[0] if isinstance(statement, ast.Assign) else statement.target).id
        node = self.of("enum-case", statement, name=name, symbol=f"{owner}.{name}")
        node.parts = {"value": self.expression(statement.value)} if statement.value is not None else {}
        return node

    def stmt_Match(self, statement: ast.Match, scope, owner) -> Node:
        node = self.of("dispatch", statement, form="match")
        arms = []
        for case in statement.cases:
            pattern = self.pattern(case.pattern)
            start = self.source.rindex(b"case", 0, pattern.start)
            body = self.block(case.body, scope, owner)
            arm = self.new("arm", start, body.end, default=self.is_wildcard(case.pattern) and case.guard is None)
            arm.parts = {"patterns": [] if arm.facts.get("default") else [pattern], "body": body}
            if case.guard is not None:
                arm.parts["guard"] = self.expression(case.guard)
            arms.append(arm)
        node.parts = {"subject": self.expression(statement.subject), "arms": arms}
        if self.covers_every_member(statement):
            node.facts["exhaustive"] = True
        return node

    def covers_every_member(self, statement: ast.Match) -> bool:
        """Whether a match with no wildcard or guard names every member of the enum its subject is, as `Suit.HEARTS`.
        shortcut: only an enum the module itself declares is known by its members; read other modules' when needed."""
        typed = self.types.get(self.span(statement.subject))
        members = self.enum_members.get(typed.instance_of) if typed is not None and typed.instance_of else None
        if members is None:
            return False
        named = set()
        for case in statement.cases:
            patterns = case.pattern.patterns if isinstance(case.pattern, ast.MatchOr) else [case.pattern]
            for pattern in patterns:
                if case.guard is not None or not isinstance(pattern, ast.MatchValue) or not isinstance(pattern.value, ast.Attribute):
                    return False
                named.add(pattern.value.attr)
        return set(members) <= named

    def is_wildcard(self, pattern: ast.pattern) -> bool:
        return isinstance(pattern, ast.MatchAs) and pattern.pattern is None and pattern.name is None

    # Declarations -------------------------------------------------------------------------------------------------

    def decorated(self, statement: ast.stmt) -> int:
        decorators = getattr(statement, "decorator_list", [])
        if decorators:
            return self.source.rindex(b"@", 0, self.span(decorators[0])[0])
        return self.span(statement)[0]

    def function(self, statement: ast.FunctionDef, scope: list[str], owner: str | None) -> Node:
        if owner == "class":
            form = "constructor" if statement.name == "__init__" else "method"
        else:
            form = "local" if owner == "function" else "function"
        node = self.new("function", self.decorated(statement), self.span(statement)[1], name=statement.name,
                        symbol=".".join([self.module, *scope, statement.name]), form=form,
                        generator=self.yields(statement), **{"async": isinstance(statement, ast.AsyncFunctionDef)})
        obligations = self.obligations.get(".".join([self.module, *scope, statement.name]))
        if obligations and owner == "class":
            node.facts["obligations"] = obligations
        node.facts["effective"] = {"visibility": visibility_of(statement.name)}
        if owner == "class" and self.belongs_to_the_class(statement):
            node.facts["modifiers"] = ["static"]
            node.facts["effective"]["static"] = True
        node.parts = {}
        if statement.decorator_list:
            node.parts["attributes"] = [self.annotation(each) for each in statement.decorator_list]
        if statement.type_params:
            node.parts["typeParameters"] = self.type_parameters(statement.type_params)
        parameters = self.parameters(statement.args)
        if owner == "class" and parameters and not self.is_static(statement) and parameters[0].facts.get("collects") is None:
            node.parts["receiver"], parameters = parameters[0], parameters[1:]
        if parameters:
            node.parts["parameters"] = parameters
        if statement.returns is not None:
            node.parts["returnType"] = self.type(statement.returns)
        with self.scoped([each for each in (node.parts.get("receiver"), *parameters) if each is not None], statement):
            node.parts["body"] = self.block(statement.body, [*scope, statement.name], "function")
        self.document(statement, node)
        return node

    def yields(self, function: ast.AST) -> bool:
        """Whether the function's own body yields, not counting a function nested in it."""
        pending = list(ast.iter_child_nodes(function))
        while pending:
            node = pending.pop()
            if isinstance(node, (ast.Yield, ast.YieldFrom)):
                return True
            if not isinstance(node, SCOPES):
                pending.extend(ast.iter_child_nodes(node))
        return False

    def written_binding(self, target: ast.expr) -> Node:
        """A binding of a target written as an expression, named as it is written: `self.total`, `(a, b)`."""
        return self.new("binding", *self.span(target), name=ast.unparse(target))

    def parameters(self, arguments: ast.arguments) -> list[Node]:
        positional = [*arguments.posonlyargs, *arguments.args]
        defaults = dict(zip(map(id, positional[len(positional) - len(arguments.defaults):]), arguments.defaults))
        defaults.update({id(each): default for each, default in zip(arguments.kwonlyargs, arguments.kw_defaults) if default is not None})
        written = [(each, None, "positional") for each in arguments.posonlyargs]
        written += [(each, None, None) for each in arguments.args]
        if arguments.vararg is not None:
            written.append((arguments.vararg, "rest", None))
        written += [(each, None, "keyword") for each in arguments.kwonlyargs]
        if arguments.kwarg is not None:
            written.append((arguments.kwarg, "keywords", None))
        return sorted((self.parameter(each, defaults.get(id(each)), collects, position) for each, collects, position in written),
                      key=lambda node: node.start)

    def parameter(self, argument: ast.arg, default: ast.expr | None, collects: str | None, position: str | None) -> Node:
        start, name_end = self.at(argument.lineno, argument.col_offset), self.at(argument.lineno, argument.col_offset) + len(argument.arg.encode())
        binding = self.new("binding", start, name_end, name=argument.arg)
        # `*args` and `**kwargs` start at their stars, which the parser leaves out of the name's position.
        start -= {"rest": 1, "keywords": 2}.get(collects or "", 0)
        node = self.new("parameter", start, self.span(argument)[1], evaluated="definition" if default is not None else None,
                        collects=collects, position=position)
        node.parts = {"binding": binding}
        if argument.annotation is not None:
            node.parts["declaredType"] = self.type(argument.annotation)
        if default is not None:
            node.parts["default"] = self.expression(default)
            node.end = max(node.end, node.parts["default"].end)
        return node

    def annotation(self, decorator: ast.expr) -> Node:
        callee = decorator.func if isinstance(decorator, ast.Call) else decorator
        node = self.of("annotation", decorator, name=ast.unparse(callee), refers=self.refers(callee))
        node.parts = {"callee": self.expression(callee)}
        if isinstance(decorator, ast.Call):
            node.parts["arguments"] = self.arguments(decorator)
        return node

    def imports(self, statement: ast.Import | ast.ImportFrom) -> list[Node]:
        if isinstance(statement, ast.Import):
            found = []
            for alias in statement.names:
                start, end = self.span(statement) if len(statement.names) == 1 else self.span(alias)
                node = self.new("import", start, end, source=alias.name, form="module", refers=self.known(alias.name),
                                resolves=self.module_paths.get(alias.name))
                if alias.asname is not None:
                    low, high = self.named_at(alias.asname, self.span(alias)[0] + len(alias.name), self.span(alias)[1])
                    node.parts = {"alias": self.new("binding", low, high, name=alias.asname)}
                self.modules.add(alias.asname or alias.name.split(".")[0])
                found.append(node)
            return found
        source = ("." * statement.level) + (statement.module or "")
        absolute = self.absolute(statement)
        wildcard = any(alias.name == "*" for alias in statement.names)
        node = self.of("import", statement, source=source, form="wildcard" if wildcard else "names",
                       relativeLevel=statement.level or None, refers=self.known(absolute), resolves=self.module_paths.get(absolute))
        bindings = []
        for alias in statement.names:
            if alias.name == "*":
                continue
            binding = self.of("import-binding", alias, name=alias.name, refers=self.known(f"{absolute}.{alias.name}") if absolute else None)
            if alias.asname is not None:
                low, high = self.named_at(alias.asname, binding.start + len(alias.name), binding.end)
                binding.parts = {"alias": self.new("binding", low, high, name=alias.asname)}
            bindings.append(binding)
        if bindings:
            node.parts = {"bindings": bindings}
        return [node]

    def absolute(self, statement: ast.ImportFrom) -> str:
        if not statement.level:
            return statement.module or ""
        parts = self.module.split(".")[:-statement.level] if self.module else []
        if statement.module:
            parts.append(statement.module)
        return ".".join(parts)

    def known(self, name: str) -> str | None:
        """The module or name an import refers to, a compiler fact: stated only for a module mypy checked."""
        return name if name and self.checked else None

    @property
    def checked(self) -> bool:
        """Whether mypy checked the module, so its names resolve: the builtins always do then."""
        return self.resolve("int") is not None

    # Types as written ---------------------------------------------------------------------------------------------

    def type(self, annotation: ast.expr) -> Node:
        if isinstance(annotation, ast.Constant) and annotation.value is None:
            return self.of("type-expression", annotation, form="keyword", name="None")
        if is_union(annotation):
            node = self.of("type-expression", annotation, form="union")
            node.parts = {"members": [self.type(member) for member in self.union(annotation)]}
            return node
        if isinstance(annotation, ast.Subscript) and self.refers(annotation.value) == "typing.Optional":
            node = self.of("type-expression", annotation, form="nullable")
            node.parts = {"element": self.type(annotation.slice)}
            return node
        if isinstance(annotation, ast.Subscript) and self.repeats_one_type(annotation):
            element = self.type(annotation.slice.elts[0])
            node = self.of("type-expression", annotation, form="array")
            node.parts = {"element": element}
            held = self.table[element.facts["resolvedType"]] if "resolvedType" in element.facts else None
            node.facts["resolvedType"] = self.typed({"text": ast.unparse(annotation), "kind": "array", "name": "builtins.tuple", "nullable": False,
                                                     "origin": "compiler", **({"args": [held], "element": held} if held else {})})
            return node
        if isinstance(annotation, ast.Subscript):
            node = self.named_type(annotation, self.refers(annotation.value))
            items = annotation.slice.elts if isinstance(annotation.slice, ast.Tuple) else [annotation.slice]
            node.parts = {"typeArguments": [self.type(item) for item in items]}
            return node
        if isinstance(annotation, (ast.Name, ast.Attribute)):
            return self.named_type(annotation, self.refers(annotation))
        if isinstance(annotation, ast.Constant) and isinstance(annotation.value, str):
            return self.named_type(annotation, self.refers(forward_reference(annotation.value)))
        return self.of("type-expression", annotation, form="opaque")

    def repeats_one_type(self, annotation: ast.Subscript) -> bool:
        written = annotation.slice
        return (self.refers(annotation.value) in ("builtins.tuple", "typing.Tuple") and isinstance(written, ast.Tuple) and len(written.elts) == 2
                and isinstance(written.elts[1], ast.Constant) and written.elts[1].value is Ellipsis)

    def named_type(self, annotation: ast.expr, refers: str | None) -> Node:
        """A written type naming a class: when mypy resolved the name, it stands for an instance of that class."""
        node = self.of("type-expression", annotation, form="named", name=written_name(annotation), refers=refers)
        if refers is not None:
            node.facts["resolvedType"] = self.typed({"text": ast.unparse(annotation), "kind": "named", "name": refers, "nullable": False,
                                                      "origin": "compiler"})
        return node

    def base(self, written: ast.expr) -> Node:
        """A class's base; one of a library mypy cannot find is named as the module's imports write it."""
        node = self.type(written)
        if node.kind == "type-expression" and node.facts.get("form") == "named" and "refers" not in node.facts:
            full = self.imported(written)
            if full is not None:
                node.facts["refers"] = full
        return node

    def imported(self, expression: ast.expr) -> str | None:
        if isinstance(expression, ast.Attribute):
            owner = self.imported(expression.value)
            return f"{owner}.{expression.attr}" if owner else None
        return self.names.get(self.span(expression)) if isinstance(expression, ast.Name) else None

    def typed(self, resolved: dict[str, object]) -> int:
        """The position of a resolved type in the file's type table, added the first time it is seen."""
        if resolved not in self.table:
            self.table.append(resolved)
        return self.table.index(resolved)

    def union(self, annotation: ast.expr) -> list[ast.expr]:
        if is_union(annotation):
            return self.union(annotation.left) + self.union(annotation.right)
        return [annotation]

    def refers(self, expression: ast.expr) -> str | None:
        named = self.named(expression)
        return named.fullname if named is not None else None

    def named(self, expression: ast.expr) -> Named | None:
        if isinstance(expression, (ast.Name, ast.Attribute)):
            return self.resolve(ast.unparse(expression))
        return None

    # Expressions --------------------------------------------------------------------------------------------------

    def expression(self, expression: ast.expr) -> Node:
        handler = getattr(self, "expr_" + type(expression).__name__, None)
        if handler is None:
            node = self.unsupported(expression)
        else:
            node = handler(expression)
        span = self.span(expression)
        if span in self.constants and node.kind in ("reference", "access"):
            node.facts["constantValue"] = self.constants[span]
        if span in self.types and node.kind != "unsupported":
            self.joined.add(span)
            node.facts["resolvedType"] = self.typed(self.types[span].to_json())
        return node

    def expr_Name(self, expression: ast.Name) -> Node:
        node = self.of("reference", expression, name=expression.id, form="self" if expression.id in ("self", "cls") else "name",
                       refers=self.names.get(self.span(expression)))
        bound = self.bound(expression.id)
        if bound is not None:
            node.links["binding"] = bound
        return node

    # Scopes -------------------------------------------------------------------------------------------------------

    @contextmanager
    def scoped(self, parameters: list[Node], function: ast.AST | None):
        """A function's, lambda's or comprehension's scope while its body is written: its parameters' bindings, and
        the names its body assigns, which hide the same names of the scopes around it."""
        scope = Scope({}, assigned_names(function) if function is not None else set(), global_names(function) if function is not None else set())
        for parameter in parameters:
            binding = parameter.parts.get("binding")
            if isinstance(binding, Node):
                scope.bindings[binding.facts["name"]] = binding
        self.scopes.append(scope)
        try:
            yield scope
        finally:
            self.scopes.pop()

    def declared(self, name: str, binding: Node) -> Node:
        if self.scopes and name not in self.scopes[-1].bindings:
            self.scopes[-1].bindings[name] = binding
        return binding

    def assignment_target(self, target: ast.expr) -> Node:
        scope = self.scopes[-1] if self.scopes else None
        if not isinstance(target, ast.Name) or scope is None or target.id in scope.bindings or target.id in scope.globals:
            return self.expression(target)
        binding = self.of("binding", target, name=target.id)
        span = self.span(target)
        if span in self.types:
            self.joined.add(span)
            binding.facts["resolvedType"] = self.typed(self.types[span].to_json())
        return self.declared(target.id, binding)

    def bound(self, name: str) -> Node | None:
        """The binding a name read in a function names: the nearest scope's, unless a scope between assigns it
        without a binding or declares it global."""
        for scope in reversed(self.scopes):
            if name in scope.globals:
                return None
            if name in scope.bindings:
                return scope.bindings[name]
            if name in scope.assigned:
                return None
        return None

    def expr_Constant(self, expression: ast.Constant) -> Node:
        value = expression.value
        if value is None:
            return self.of("literal", expression, literalKind="null")
        if value is Ellipsis:
            return self.of("literal", expression, literalKind="ellipsis")
        if isinstance(value, bool):
            node = self.of("literal", expression, literalKind="boolean")
            node.facts["value"] = value
            return node
        if isinstance(value, int):
            return self.of("literal", expression, literalKind="integer", value=str(value))
        if isinstance(value, (float, complex)):
            return self.of("literal", expression, literalKind="float", value=repr(value))
        if isinstance(value, bytes):
            return self.of("literal", expression, literalKind="bytes")
        node = self.of("literal", expression, literalKind="string")
        node.facts["value"] = value
        return node

    def expr_JoinedStr(self, expression: ast.JoinedStr) -> Node:
        node = self.of("interpolation", expression)
        parts = []
        for part in expression.values:
            if isinstance(part, ast.Constant):
                text = self.of("text", part)
                text.facts["value"] = part.value
                parts.append(text)
            elif isinstance(part, ast.FormattedValue):
                inner = self.expression(part.value)
                if part.conversion != -1:
                    inner.facts["conversion"] = "!" + chr(part.conversion)
                parts.append(inner)
        node.parts = {"parts": parts}
        return node

    def expr_Attribute(self, expression: ast.Attribute) -> Node:
        named = self.named(expression.value) if isinstance(expression.value, ast.Name) else None
        static = isinstance(expression.value, ast.Name) and (expression.value.id in self.modules or (named is not None and named.is_class))
        node = self.of("access", expression, form="static" if static else "instance")
        end = node.end
        member = self.new("reference", end - len(expression.attr.encode()), end, name=expression.attr, form="name",
                          refers=self.names.get((end - len(expression.attr.encode()), end)))
        declared = self.instance_fields.get((expression.lineno, expression.col_offset))
        if declared is not None:
            member.facts["symbol"] = declared
            member.facts["effective"] = {"visibility": visibility_of(expression.attr)}
            member.facts.pop("refers", None)
            self.instance_members.append(member)
        node.parts = {"subject": self.expression(expression.value), "member": member}
        return node

    def builds_its_own_class(self, callee: ast.expr) -> bool:
        """Whether a callee is the class of an object: `type(x)` with one argument, or `x.__class__`."""
        if isinstance(callee, ast.Attribute):
            return callee.attr == "__class__"
        if isinstance(callee, ast.Call) and len(callee.args) == 1 and not callee.keywords:
            builtin = self.named(callee.func)
            return builtin is not None and builtin.fullname == "builtins.type"
        return False

    def expr_Subscript(self, expression: ast.Subscript) -> Node:
        node = self.of("index", expression)
        node.parts = {"subject": self.expression(expression.value), "key": self.expression(expression.slice)}
        return node

    def expr_Call(self, expression: ast.Call) -> Node:
        named = self.named(expression.func)
        if self.is_type_test(expression):
            return self.type_test(expression)
        if named is not None and named.fullname == "typing.cast" and len(expression.args) == 2 and not expression.keywords:
            node = self.of("cast", expression, form="assertion")
            node.parts = {"operand": self.expression(expression.args[1]), "targetType": self.type(expression.args[0])}
            return node
        construction = (named is not None and named.is_class) or self.builds_its_own_class(expression.func)
        node = self.of("construction" if construction else "call", expression)
        node.parts = {"callee": self.expression(expression.func), "arguments": self.arguments(expression)}
        target = self.targets.get(self.span(expression))
        if target is not None:
            node.facts["target"] = target
        return node

    def belongs_to_the_class(self, statement: ast.FunctionDef | ast.AsyncFunctionDef) -> bool:
        """Whether a method is called on the class rather than an instance: a `staticmethod` or a `classmethod`."""
        return self.is_static(statement) or any(
            self.refers(each) == "builtins.classmethod" or (isinstance(each, ast.Name) and each.id == "classmethod")
            for each in statement.decorator_list)

    def is_static(self, statement: ast.FunctionDef | ast.AsyncFunctionDef) -> bool:
        """Whether a method is a `staticmethod`, so it takes no `self` or `cls`."""
        return any(self.refers(each) == "builtins.staticmethod" or (isinstance(each, ast.Name) and each.id == "staticmethod")
                   for each in statement.decorator_list)

    def is_type_test(self, call: ast.Call) -> bool:
        """Whether a call is the builtin `isinstance(x, A)`, as the compiler resolves it."""
        named = self.named(call.func)
        return named is not None and named.fullname == "builtins.isinstance" and len(call.args) == 2 and not call.keywords

    def type_parameters(self, written: list[ast.type_param]) -> list[Node]:
        """PEP 695 type parameters, `[T: int = str]`: each its name, its bound as the constraint, and its default."""
        found = []
        for parameter in written:
            node = self.of("type-parameter", parameter, name=parameter.name)
            node.parts = {}
            if getattr(parameter, "bound", None) is not None:
                node.parts["constraint"] = self.type(parameter.bound)
            if getattr(parameter, "default_value", None) is not None:
                node.parts["default"] = self.type(parameter.default_value)
            found.append(node)
        return found

    def stmt_TypeAlias(self, statement: ast.TypeAlias, scope, owner) -> Node:
        node = self.of("alias", statement, name=statement.name.id, symbol=".".join([self.module, *scope, statement.name.id]))
        node.parts = {"underlyingType": self.type(statement.value)}
        if statement.type_params:
            node.parts["typeParameters"] = self.type_parameters(statement.type_params)
        return node

    def type_test(self, call: ast.Call) -> Node:
        """`isinstance(x, A)`, the builtin as the compiler resolves it: a type test of x against A, or against the
        union of a tuple's types."""
        subject, tested = call.args
        node = self.of("type-test", call, form="isinstance")
        if isinstance(tested, ast.Tuple):
            union = self.of("type-expression", tested, form="union")
            union.parts = {"members": [self.type(each) for each in tested.elts]}
            tested_type = union
        else:
            tested_type = self.type(tested)
        node.parts = {"subject": self.expression(subject), "testedType": tested_type}
        return node

    def arguments(self, call: ast.Call) -> list[Node]:
        found = []
        for argument in call.args:
            if isinstance(argument, ast.Starred):
                node = self.of("argument", argument, spread="positional")
                node.parts = {"value": self.expression(argument.value)}
            else:
                value = self.expression(argument)
                node = self.new("argument", value.start, value.end)
                node.parts = {"value": value}
            found.append(node)
        for keyword in call.keywords:
            if keyword.arg is None:
                node = self.of("argument", keyword, spread="keyed")
            else:
                node = self.of("argument", keyword, label=keyword.arg)
            node.parts = {"value": self.expression(keyword.value)}
            found.append(node)
        return sorted(found, key=lambda node: node.start)

    def expr_Compare(self, expression: ast.Compare) -> Node:
        operators = [COMPARISONS[type(op)] for op in expression.ops]
        node = self.of("comparison", expression, operators=operators, operator=operators[0] if len(operators) == 1 else None)
        operands = [self.expression(expression.left), *(self.expression(each) for each in expression.comparators)]
        node.parts = {"operands": operands}
        node.links = {"left": operands[0], "right": operands[-1]}
        return node

    def expr_BoolOp(self, expression: ast.BoolOp) -> Node:
        operator = "and" if isinstance(expression.op, ast.And) else "or"
        left = self.expression(expression.values[0])
        for value in expression.values[1:]:
            right = self.expression(value)
            joined = self.new("logical", left.start, right.end, operator=operator)
            joined.parts = {"left": left, "right": right}
            left = joined
        return left

    def expr_BinOp(self, expression: ast.BinOp) -> Node:
        node = self.of("binary", expression, operator=BINARIES[type(expression.op)])
        node.parts = {"left": self.expression(expression.left), "right": self.expression(expression.right)}
        return node

    def expr_UnaryOp(self, expression: ast.UnaryOp) -> Node:
        if isinstance(expression.op, ast.Not) and isinstance(expression.operand, ast.Call) and self.is_type_test(expression.operand):
            node = self.type_test(expression.operand)
            node.start, node.end = self.span(expression)
            node.facts["negated"] = True
            return node
        node = self.of("unary", expression, operator=UNARIES[type(expression.op)])
        node.parts = {"operand": self.expression(expression.operand)}
        return node

    def expr_IfExp(self, expression: ast.IfExp) -> Node:
        node = self.of("conditional", expression)
        node.parts = {"condition": self.expression(expression.test), "consequent": self.expression(expression.body),
                      "alternative": self.expression(expression.orelse)}
        return node

    def expr_Lambda(self, expression: ast.Lambda) -> Node:
        node = self.of("function", expression, form="lambda")
        parameters = self.parameters(expression.args)
        node.parts = {"parameters": parameters} if parameters else {}
        with self.scoped(parameters, None):
            node.parts["body"] = self.expression(expression.body)
        return node

    def expr_Await(self, expression: ast.Await) -> Node:
        node = self.of("await", expression)
        node.parts = {"operand": self.expression(expression.value)}
        return node

    def expr_Yield(self, expression: ast.Yield, delegates: bool = False) -> Node:
        node = self.of("yield", expression, delegates=delegates)
        if expression.value is not None:
            node.parts = {"value": self.expression(expression.value)}
        return node

    def expr_YieldFrom(self, expression: ast.YieldFrom) -> Node:
        return self.expr_Yield(expression, delegates=True)

    def expr_NamedExpr(self, expression: ast.NamedExpr) -> Node:
        node = self.of("assignment", expression, mode="assign")
        node.parts = {"targets": [self.expression(expression.target)], "values": [self.expression(expression.value)]}
        return node

    def expr_Dict(self, expression: ast.Dict) -> Node:
        node = self.of("collection", expression, form="map")
        entries = []
        for key, value in zip(expression.keys, expression.values):
            held = self.expression(value)
            if key is None:
                entry = self.new("entry", self.source.rindex(b"**", 0, held.start), held.end, expansion="keyed")
                entry.parts = {"value": held}
            else:
                written = self.expression(key)
                entry = self.new("entry", written.start, held.end)
                entry.parts = {"key": written, "value": held}
            entries.append(entry)
        node.parts = {"entries": entries}
        return node

    def sequence(self, expression: ast.List | ast.Tuple | ast.Set, form: str) -> Node:
        node = self.of("collection", expression, form=form)
        entries = []
        for element in expression.elts:
            if isinstance(element, ast.Starred):
                entry = self.of("entry", element, expansion="positional")
                entry.parts = {"value": self.expression(element.value)}
            else:
                held = self.expression(element)
                entry = self.new("entry", held.start, held.end)
                entry.parts = {"value": held}
            entries.append(entry)
        node.parts = {"entries": entries}
        return node

    def expr_List(self, expression) -> Node:
        return self.sequence(expression, "list")

    def expr_Tuple(self, expression) -> Node:
        return self.sequence(expression, "tuple")

    def expr_Set(self, expression) -> Node:
        return self.sequence(expression, "set")

    def comprehension(self, expression: ast.AST) -> Node:
        node = self.of("comprehension", expression, form=COMPREHENSIONS[type(expression)])
        with self.scoped([], None):
            clauses = self.clauses(expression)
            if isinstance(expression, ast.DictComp):
                node.parts = {"key": self.expression(expression.key), "value": self.expression(expression.value)}
            else:
                node.parts = {"element": self.expression(expression.elt)}
        node.parts["clauses"] = clauses
        return node

    def clauses(self, expression: ast.AST) -> list[Node]:
        clauses = []
        for generator in expression.generators:
            iterable = self.expression(generator.iter)
            start = self.source.rindex(b"for", 0, self.span(generator.target)[0])
            if generator.is_async:
                start = self.source.rindex(b"async", 0, start)
            clause = self.new("comprehension-clause", start, iterable.end, form="for", **{"async": bool(generator.is_async)})
            clause.parts = {"bindings": self.bindings(generator.target), "iterable": iterable}
            clauses.append(clause)
            for condition in generator.ifs:
                tested = self.expression(condition)
                guard = self.new("comprehension-clause", self.source.rindex(b"if", 0, tested.start), tested.end, form="if")
                guard.parts = {"condition": tested}
                clauses.append(guard)
        return clauses

    expr_ListComp = expr_SetComp = expr_GeneratorExp = expr_DictComp = comprehension

    def expr_Slice(self, expression: ast.Slice) -> Node:
        node = self.of("range", expression)
        node.parts = {role: self.expression(each) for role, each in (("start", expression.lower), ("end", expression.upper), ("step", expression.step)) if each is not None}
        return node

    def bindings(self, target: ast.expr) -> list[Node]:
        if isinstance(target, ast.Name):
            return [self.declared(target.id, self.of("binding", target, name=target.id))]
        if isinstance(target, (ast.Tuple, ast.List)):
            return [binding for element in target.elts for binding in self.bindings(element)]
        if isinstance(target, ast.Starred):
            return self.bindings(target.value)
        return [self.of("binding", target, name=ast.unparse(target))]

    # Patterns -----------------------------------------------------------------------------------------------------

    def pattern(self, pattern: ast.pattern) -> Node:
        if isinstance(pattern, ast.MatchValue):
            node = self.of("pattern", pattern, form="value")
            node.parts = {"value": self.expression(pattern.value)}
        elif isinstance(pattern, ast.MatchSingleton):
            node = self.of("pattern", pattern, form="value")
            node.parts = {"value": self.expr_Constant(ast.Constant(pattern.value, lineno=pattern.lineno, col_offset=pattern.col_offset,
                                                                   end_lineno=pattern.end_lineno, end_col_offset=pattern.end_col_offset))}
        elif isinstance(pattern, ast.MatchAs):
            node = self.of("pattern", pattern, form="wildcard" if pattern.name is None and pattern.pattern is None else "binding")
            if pattern.pattern is not None:
                node.parts["subpatterns"] = [self.pattern(pattern.pattern)]
            if pattern.name is not None:
                node.parts["bindings"] = [self.declared(pattern.name, self.new("binding", node.end - len(pattern.name.encode()), node.end, name=pattern.name))]
        elif isinstance(pattern, ast.MatchStar):
            node = self.of("pattern", pattern, form="rest")
            if pattern.name is not None:
                node.parts = {"bindings": [self.declared(pattern.name, self.new("binding", node.end - len(pattern.name.encode()), node.end, name=pattern.name))]}
        elif isinstance(pattern, ast.MatchOr):
            node = self.of("pattern", pattern, form="or")
            node.parts = {"subpatterns": [self.pattern(each) for each in pattern.patterns]}
        elif isinstance(pattern, ast.MatchSequence):
            node = self.of("pattern", pattern, form="sequence")
            node.parts = {"subpatterns": [self.pattern(each) for each in pattern.patterns]}
        elif isinstance(pattern, ast.MatchMapping):
            node = self.of("pattern", pattern, form="mapping")
            node.parts = {"subpatterns": [self.pattern(each) for each in pattern.patterns]}
            if pattern.rest is not None:
                low, high = self.named_at(pattern.rest, node.start, node.end)
                node.parts["bindings"] = [self.declared(pattern.rest, self.new("binding", low, high, name=pattern.rest))]
        else:
            node = self.of("pattern", pattern, form="record")
            node.parts = {"constrainedType": self.type(pattern.cls),
                          "subpatterns": [self.pattern(each) for each in [*pattern.patterns, *pattern.kwd_patterns]]}
        node.parts = {role: held for role, held in node.parts.items() if held != []}
        return node

    # Comments -----------------------------------------------------------------------------------------------------

    def comments(self, root: Node, nodes: list[Node]) -> list[dict[str, object]]:
        """Every comment of the module: its line comments, attached to the statement they lead or trail, and its
        docstrings, attached to what they document."""
        found: list[tuple[int, int, str, Node | None, bool]] = []
        text = self.source.decode(errors="replace")
        lines = text.splitlines(keepends=True)
        for token in tokenize.generate_tokens(io.StringIO(text).readline):
            if token.type != tokenize.COMMENT:
                continue
            line, column = token.start
            start = self.at(line, len(lines[line - 1][:column].encode()))
            end = start + len(token.string.encode())
            owner, trailing = self.owner_of(start, end, nodes)
            found.append((start, end, "line", owner, trailing))
        described: dict[int, dict[str, object]] = {}
        for literal, owner in self.docstrings:
            start, end = self.span(literal)
            found.append((start, end, "doc", owner, False))
            if isinstance(literal.value, str):
                described[start] = self.described(literal.value)
        comments = []
        for index, (start, end, form, owner, trailing) in enumerate(sorted(found, key=lambda each: each[0])):
            comment = {"id": index, "form": form, "text": self.text(start, end), "span": [start, end, self.line(start)]}
            if owner is not None:
                comment["attached"] = owner.id
            if trailing:
                comment["trailing"] = True
            if form == "line":
                comment["fragment"] = fragment(self.text(start, end)[1:])
            if form == "doc":
                comment.update(described.get(start, {}))
            comments.append(comment)
        return comments

    def described(self, text: str) -> dict[str, object]:
        """What a docstring says, as the contract writes it: its prose, its tagged parts and what it points at."""
        read = docstrings.read(text)
        refs = self.references.of(text) if self.references is not None else []
        said = {"description": read.description, "tags": [tag.wire() for tag in read.tags], "refs": refs}
        return {key: value for key, value in said.items() if value}

    def owner_of(self, start: int, end: int, nodes: list[Node]) -> tuple[Node | None, bool]:
        line_start = self.source.rfind(b"\n", 0, start) + 1
        if self.source[line_start:start].strip():
            owners = [node for node in nodes if line_start <= node.start < start and node.kind not in ("file", "module", "block")]
            return (owners[0] if owners else None), True
        after, blank = end, False
        while after < len(self.source):
            if self.source[after:after + 1] == b"\n" and self.source[after + 1:].lstrip(b" \t\r").startswith(b"\n"):
                blank = True
            if self.source[after:after + 1] in (b" ", b"\t", b"\r", b"\n"):
                after += 1
            elif self.source[after:after + 1] == b"#":
                after = self.source.find(b"\n", after)
                after = len(self.source) if after < 0 else after
            else:
                break
        if blank:
            return None, False
        owners = [node for node in nodes if node.start == after and node.kind not in ("file", "module", "block")]
        return (owners[0] if owners else None), False


def is_union(annotation: ast.expr) -> bool:
    """Whether an annotation is written `A | B`."""
    return isinstance(annotation, ast.BinOp) and isinstance(annotation.op, ast.BitOr)


def fragment(words: str) -> dict[str, object]:
    """What Python's parser makes of a comment's words read as code; the shared rule decides whether it is code."""
    text = words.strip()
    try:
        body = ast.parse(text).body if text else []
    except (SyntaxError, ValueError):
        return {"context": "statement", "diagnostics": 1, "statements": 0}
    read: dict[str, object] = {"context": "statement", "diagnostics": 0, "statements": len(body)}
    if len(body) == 1 and isinstance(body[0], ast.Expr):
        # The lone expression's kind is what the translation makes of it, as for any expression of the file.
        read["expressionKind"] = Translator(text.encode(), "", lambda name: None, {}).expression(body[0].value).kind
    return read


def numbered(root: Node) -> list[Node]:
    """Numbers every node in pre-order, its children in source order, and lists them by number."""
    order: list[Node] = []
    pending = [root]
    while pending:
        node = pending.pop()
        node.id = len(order)
        order.append(node)
        pending.extend(reversed(node.children()))
    return order


def wire(node: Node, starts: list[int]) -> dict[str, object]:
    """The node as the stream writes it, its line read off the file's line starts."""
    out: dict[str, object] = {"id": node.id, "kind": node.kind, "span": [node.start, node.end, bisect.bisect_right(starts, node.start)]}
    out.update(node.facts)
    if node.parts:
        out["parts"] = {role: [wire(child, starts) for child in held] if isinstance(held, list) else wire(held, starts)
                        for role, held in node.parts.items()}
    if node.links:
        out["links"] = {name: [each.id for each in target] if isinstance(target, list) else target.id for name, target in node.links.items()}
    return out


def written_name(annotation: ast.expr) -> str:
    """The name a written type gives its class as written: the subscripted name of a generic, the text of a quoted one."""
    if isinstance(annotation, ast.Subscript):
        return ast.unparse(annotation.value)
    if isinstance(annotation, ast.Constant) and isinstance(annotation.value, str):
        return annotation.value
    return ast.unparse(annotation)


def assigned_names(function: ast.AST) -> set[str]:
    """The bare names a function's own body assigns, not those of a function or class nested in it."""
    names: set[str] = set()
    pending = list(ast.iter_child_nodes(function))
    while pending:
        node = pending.pop()
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef, ast.Lambda)):
            continue
        if isinstance(node, ast.Name) and isinstance(node.ctx, ast.Store):
            names.add(node.id)
        pending.extend(ast.iter_child_nodes(node))
    return names - {name for node in ast.walk(function) if isinstance(node, (ast.Global, ast.Nonlocal)) for name in node.names}


def global_names(function: ast.AST) -> set[str]:
    """The names a function declares global: read there, they name the module's, never a scope around it."""
    return {name for node in ast.walk(function) if isinstance(node, ast.Global) for name in node.names}


def visibility_of(name: str) -> str:
    """Python's convention for who may use a name: a leading underscore keeps it private, a dunder is the language's own."""
    if name.startswith("_") and not (name.startswith("__") and name.endswith("__")):
        return "private"
    return "public"


def shared(field: Node, static: bool) -> Node:
    """A class-body attribute every instance shares, or one each instance holds (a dataclass field, an annotation)."""
    field.facts["effective"] = {"static": static}
    return field


def instance_fields(statement: ast.ClassDef, owner: str) -> dict[tuple[int, int], str]:
    """The instance attributes a class's `__init__` declares: the first `self.x = ...` of each name the class body does
    not declare, by the position of its target, with the symbol of the field it declares."""
    in_body = {target.id for each in statement.body if isinstance(each, (ast.Assign, ast.AnnAssign))
               for target in (each.targets if isinstance(each, ast.Assign) else [each.target]) if isinstance(target, ast.Name)}
    found: dict[tuple[int, int], str] = {}
    for each in statement.body:
        if not isinstance(each, (ast.FunctionDef, ast.AsyncFunctionDef)) or each.name != "__init__" or not each.args.args:
            continue
        own = each.args.args[0].arg
        for written in ast.walk(each):
            targets = written.targets if isinstance(written, ast.Assign) else [written.target] if isinstance(written, ast.AnnAssign) else []
            for target in targets:
                if (isinstance(target, ast.Attribute) and isinstance(target.value, ast.Name) and target.value.id == own
                        and target.attr not in in_body and f"{owner}.{target.attr}" not in found.values()):
                    found[(target.lineno, target.col_offset)] = f"{owner}.{target.attr}"
    return found
