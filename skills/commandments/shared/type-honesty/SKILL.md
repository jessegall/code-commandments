---
name: commandments-shared-type-honesty
description: "Writing a check for a case the type already rules out, widening a type to make something pass, a method that changes an object it was handed and returns nothing, a field saved to a local and restored later, an override that only throws, a parameter or private member nothing uses, or a getter that returns a constant. Read this BEFORE you add a defence beside a declaration, and when a type-honesty finding points here."
---

# Type honesty — what the code declares is what it does

> 🔱 **Load `fix-at-the-source` first — the rule above all.** Every sin is a symptom; trace the value to where it is BORN and fix it there, never where it surfaces. This skill serves that one.

> A declaration is a promise to the next reader. A type, a signature, a class header and a property must each tell
> the truth about what is there.
> Read this before you widen a type to make something pass, add a check "just in case", keep a member "for later", or
> override a method to refuse it, and when a type-honesty finding points here.
> The examples are pseudocode: read them as the language you are writing.
> An arrow in an example (`←` or `↑`) marks the line the lesson is about.

## The principle

**What the code declares and what the code does must be the same thing.**

A reader trusts declarations so they do not have to read bodies. Each sin here is a declaration that says one thing
while the code does another:

- a **guard** for a case the type already rules out, or a **type** that hides a case the guard knows about;
- a **signature** that takes a value it never uses, or changes a value it never admits to changing;
- a **field** that is really a per-call input, saved and put back;
- a **subtype** that claims a contract and throws when asked to keep it;
- a **computed property** that computes nothing, and a **private member** nothing calls.

The fix is always to make the declaration true, never to add a second defence beside it. When a check and a type
disagree, one of them is wrong: find out which, and correct that one.

## The sins

### impossible-guard

A check for a missing value on a variable whose type says it is always there. One of the two is wrong, and both are
worth knowing. If the type is right, delete the guard. If the value really can be missing, say so in the type and
decide the absence where the value is born.

```pseudo
// Bad
function ship(order: Order) {
    if (order == null) {   // ← the type says this cannot happen
        return
    }

    courier.book(order)
}

// Good: the type is right, so the guard goes
function ship(order: Order) {
    courier.book(order)
}
```

### filled-parameter

A method that returns nothing and writes a field of an object it was handed, while its caller reads that field
afterwards. The signature says the object goes in; nothing says it comes out changed. A method that works something
out gives it back.

```pseudo
// Bad
function fillCounts(state: ExportState, run: string): void {
    state.rows = api.countRows(run)   // ← changes the caller's object; the signature does not say so
}

state = ExportState()
fillCounts(state, run)
print(state.rows)

// Good
function countedRows(run: string): int {
    return api.countRows(run)
}

state = ExportState(rows: countedRows(run))
```

### scratch-state-restore

A method saves one of its own fields to a local, overwrites the field, does its work, and restores it. The field is
not state of the object at all: it is an input of this one call. Pass it as a parameter.

```pseudo
// Bad
class Router {
    prefix: string

    function nest(segment, routes) {
        parent = this.prefix   // ← saved here
        this.prefix = parent + "/" + segment

        try {
            return routes.map(route => this.prefix + "#" + route)
        } finally {
            this.prefix = parent   // ← and put back here: it was never the object's state
        }
    }
}

// Good
class Router {
    function nest(prefix, segment, routes) {
        nested = prefix + "/" + segment

        return routes.map(route => nested + "#" + route)
    }
}
```

### refused-bequest

A method that overrides or implements an inherited one only to throw. The class says "I am a Ledger" and then
refuses to be one. Split the contract so the class implements only what it can do, or hold the parent instead of
extending it.

```pseudo
// Bad
class ReadOnlyLedger extends Ledger {
    function post(amount) {
        throw LedgerIsReadOnly.forPosting(amount)   // ← inherits post() only to refuse it
    }
}

// Good: it holds a ledger and offers only what a report may do
class LedgerReport {
    constructor(ledger: Ledger) { this.ledger = ledger }

    function balance() { return this.ledger.balance() }
}
```

### unused-parameter

A parameter the body never reads, on a method no override could need it for. Every caller still has to find a value
for it. Remove it and the argument at each call, or use it where it was meant to be used.

```pseudo
// Bad
function charge(token: string, amount: Money): string {   // ← amount is never read
    return gateway.send(token)
}

// Good
function charge(token: string, amount: Money): string {
    return gateway.send(token, amount)
}
```

### unused-private-member

A private method nothing in its class calls, or a private field nothing reads. It is dead, and the class still
carries it. Delete it, or call it from where it was meant to be used.

```pseudo
// Bad
class Cart {
    private lines: Line[]
    private lastTouched: Time          // ← never read

    private function recalculate() { … }   // ← never called
}

// Good
class Cart {
    private lines: Line[]
}
```

### useless-property-hook

A property getter that reads nothing from the object. It yields the same value however the instance is built, so it
is a stored value written as a computed one. Store it. Keep a getter only when its body derives from the object's
state.

```pseudo
// Bad
class LabelDefaults {
    get maxWeight(): Weight {
        return Weight(23000)   // ← reads nothing from the object
    }
}

// Good
class LabelDefaults {
    maxWeight: Weight = Weight(23000)
}
```

### python-constant-property — in Python

The same sin in Python: an `@property` whose body never reads `self`.

```python
# Bad
class Parcel:
    @property
    def kind(self) -> str:
        return "box"   # ← never reads self

# Good
class Parcel:
    kind: ClassVar[str] = "box"
```

## In your language

- **PHP.** A getter is a property hook (`get => …`); a stored value is a plain (often `readonly`) property. A check
  that contradicts the type is `=== null` on a non-nullable parameter.
- **Python.** The impossible guard is `if x is None` on a parameter not typed `| None`; a per-call input kept on
  `self` and restored in a `finally` is the scratch state.
- **C#.** A getter that reads no instance state should be an auto-property with an initialiser, or a constant.
- **TypeScript.** `get x() { return 5 }` is a field; an `if (!order)` on a parameter typed `Order` is the impossible
  guard.
- **Go.** There is no inheritance to refuse, but an interface method implemented only to panic is the same sin:
  split the interface.

### untyped-class-constant — in PHP

A class constant declared without a type. From PHP 8.3 a constant states its type like a property does, so a reader,
a subclass that overrides it and the type checker all know what it holds. Write the type after `const`.

```php
// Bad
private const ATTEMPTS = 5;        // ← what it holds is left to the reader

// Good
private const int ATTEMPTS = 5;
```

## Commands

- `{{binary}} judge --skill=shared/type-honesty` — find every one of these in the codebase.
- `{{binary}} info <sin>` — what one rule flags, why it is a sin, and the fix. The sins here: `filled-parameter`, `impossible-guard`, `python-constant-property`, `refused-bequest`, `scratch-state-restore`, `untyped-class-constant`, `unused-parameter`, `unused-private-member`, `useless-property-hook`.
- `{{binary}} report --detector=<Detector> --reason="…" --best-design="…" --ref=path:line` — the flagged code is CORRECT under the architecture and the rule is wrong. That is the only thing a report claims: a finding you agree with is yours to fix, however far the fix cascades.

## Reference

- [What fires, and why](reference/detectors.md) — the symptom each detector flags, for when you are holding a finding.

## Related skills

- [`shared/absence`](../absence/SKILL.md) — the other half: deciding where a value that really can be missing is handled.
