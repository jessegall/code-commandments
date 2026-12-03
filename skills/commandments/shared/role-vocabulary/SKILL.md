---
name: commandments-shared-role-vocabulary
description: "Writing a class that keeps items under a key (a lookup table, a store with `register` and `get`), an add-and-iterate collection, or an if/else-if chain that picks the first matching handler, or naming a class `*Registry`, `*Set` or `*Resolver`. Read this BEFORE you hand-roll one, and when a role-vocabulary finding points here."
---

# Role vocabulary — the name is the contract

> 🔱 **Load `fix-at-the-source` first — the rule above all.** Every sin is a symptom; trace the value to where it is BORN and fix it there, never where it surfaces. This skill serves that one.

> Three shapes come back in every codebase: a keyed store, a membership set, and a first-match dispatch. Each has a
> name and a contract. Use the name, keep the contract, and write the plumbing once.
> Read this before you write a class that keeps things under a key, a class that collects and iterates, or an
> if/else-if chain that picks the first matching handler, and before you name a class `…Registry`, `…Set` or
> `…Resolver`, and when a role-vocabulary finding points here.
> The examples are pseudocode: read them as the language you are writing.
> An arrow in an example (`←` or `↑`) marks the line the lesson is about.

## The principle

**If a class is one of these shapes, name it for the role and build it on the one base. If it is named for a role,
it must behave like one.**

| Role | What it is | Contract |
|---|---|---|
| **Registry** | a keyed store | `register(key, item)`, `get(key)` gives the item or fails by name, `has(key)`, `all()` |
| **Set** | membership and iteration, no keys | `add(item)`, `has(item)`, `all()`; no lookup by key |
| **Resolver** | first-match dispatch | runs its predicates in order and gives the first match's result |

The relationship runs both ways. A class that fills a map under a key and throws on a missing key is a Registry
whether it says so or not: name it one and extend the project's `Registry` base, so `register`, `get` and `has` are
written once for the whole project. And a class called `HandlerRegistry` makes a promise to every reader: `get`
never returns nothing, and it does not also resolve, query or assemble. A role class does one job.

When a role has to decide "is this one of mine?", it asks the type (a marker interface), never a list of class
names kept by hand.

## The sins

### hand-rolled-registry

A class that writes its own keyed store: a private map, a method that fills it under a key, a getter that throws on
a missing key. Every such class repeats the same twenty lines and gets the miss slightly different. Extend the one
`Registry` base and state only what the registry holds.

```pseudo
// Bad
class PaymentHandlers {
    private handlers: map<string, PaymentHandler> = {}   // ← the same store every registry writes again

    function register(method: string, handler: PaymentHandler) {
        this.handlers[method] = handler
    }

    function get(method: string): PaymentHandler {
        if (method not in this.handlers) {
            throw UnknownPaymentMethod.named(method)
        }

        return this.handlers[method]
    }

    function has(method: string): bool {
        return method in this.handlers
    }
}

// Good: the plumbing lives in the base, once
class PaymentHandlerRegistry extends Registry<string, PaymentHandler> {
// ↑ it only says what it holds
}
```

## In your language

- **PHP.** `final class PaymentHandlerRegistry extends Registry`, with the item type in a `@extends` docblock. A
  project without a `Registry` base writes one first: a small abstract class, written once.
- **Python.** A generic base class, `class Registry(Generic[K, V])`; a plain `dict` passed around is not a Registry,
  because nothing names the miss.
- **C#.** `abstract class Registry<TKey, TItem>`; `get` throws a named exception, a separate `TryGet` may answer
  with a `bool`.
- **TypeScript.** `class PaymentHandlerRegistry extends Registry<Method, PaymentHandler>`; a `Map` exported from a
  module is the hand-rolled form.
- **Go.** A generic `Registry[K comparable, V any]` struct embedded in the concrete type.

### name-repeats-context

A parameter's name opens with a word its class or method name already says: `GreenhouseClimate::keepWarm($greenhouseNightCelsius)`.
The context says whose value it is; the parameter says only what the value is. Drop the leading word where the shorter
name is still two words and free in the method. A name whose first two words spell a type of the project, or the type
the parameter holds, keeps them.

```pseudo
// Bad
class GreenhouseClimate {
    function keepWarm(greenhouseNightCelsius: int)   // ← the class already says greenhouse
}

// Good
class GreenhouseClimate {
    function keepWarm(nightCelsius: int)
}
```

## Commands

- `{{binary}} judge --skill=shared/role-vocabulary` — find every one of these in the codebase.
- `{{binary}} info <sin>` — what one rule flags, why it is a sin, and the fix. The sins here: `hand-rolled-registry`, `name-repeats-context`.
- `{{binary}} report --detector=<Detector> --reason="…" --best-design="…" --ref=path:line` — the flagged code is CORRECT under the architecture and the rule is wrong. That is the only thing a report claims: a finding you agree with is yours to fix, however far the fix cascades.

## Reference

- [What fires, and why](reference/detectors.md) — the symptom each detector flags, for when you are holding a finding.

## Related skills

- [`shared/absence`](../absence/SKILL.md) — why a registry's `get` gives the item or fails by name.
- [`shared/duplication`](../duplication/SKILL.md) — the plumbing a base class writes once.
