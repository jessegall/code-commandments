---
name: commandments-shared-exceptions
description: "Writing a `throw`/`raise`, a `try`/`catch`/`except`, or an exception class in any language. Read this BEFORE an empty catch, a catch that returns null or rethrows what it caught, a new failure thrown inside a catch, or `throw new Exception(\"…\")`, and when an exceptions finding points here."
---

# Exceptions — fail loud, named, with the cause

> 🔱 **Load `fix-at-the-source` first — the rule above all.** Every sin is a symptom; trace the value to where it is BORN and fix it there, never where it surfaces. This skill serves that one.

> A failure should be loud, have a name, and carry where it started.
> Read this before you write a `throw`, a `try`/`catch`, or an exception type in any language, and when an
> exceptions finding points here.
> The examples are pseudocode: read them as the language you are writing.
> An arrow in an example (`←` or `↑`) marks the line the lesson is about.

## The principle

**Fail by name, at the source, and never turn a failure into an answer.**

A failure is information: what went wrong, to what, and where it began. Each rule here protects one part of it.

1. **A failure has a name.** Throw a type of its own (`OrderNotFound`), never the language's catch-all (`Exception`,
   `Error`, `RuntimeError`). A name is something a caller can catch, a test can expect, and a log can count.
2. **The failure writes its own sentence.** A named constructor takes the values involved (`OrderNotFound.withId(id)`)
   and builds the message once. The throw site passes facts, not prose, so the same failure reads the same everywhere.
3. **Catch only to do something.** Handle it, add what the caller needs, or release what was held. A `catch` that
   does nothing useful should not be written; the failure travels by itself.
4. **A failure never becomes a value.** An empty `catch`, or one that returns `null`, `false` or `[]`, turns "it broke"
   into something that looks like an answer. The caller carries on with a wrong answer.
5. **Wrapping keeps the cause.** When a caught failure is replaced by one of your own, the original goes along as its
   cause. Otherwise the trace of where it started is gone.

```pseudo
// Bad: the caller of load() can never tell "no settings" from "the disk is broken"
function load(): Settings? {
    try {
        return Settings.from(file.read(path))
    } catch (failure) {
        return null
    }
}

// Good: it either gives settings or says, by name, why it cannot
function load(): Settings {
    try {
        return Settings.from(file.read(path))
    } catch (failure: FileUnreadable) {
        throw SettingsUnavailable.at(path, cause: failure)
    }
}
```

## The sins

### swallow-catch

A `catch` whose body is empty, or only returns `null`/`false`/an empty value, or moves on. The failure becomes
something that looks like an answer. Let it throw, or surface it by name with its cause. Skipping a failure is only
right at one named boundary that logs it.

```pseudo
// Bad
function rate(currency): Rate? {
    try {
        return exchange.fetch(currency)
    } catch (failure) {
        return null   // ← the failure now looks like "no rate"
    }
}

// Good
function rate(currency): Rate {
    try {
        return exchange.fetch(currency)
    } catch (failure: ExchangeDown) {
        throw RateUnavailable.for(currency, cause: failure)
    }
}
```

### rethrown-unchanged

A `catch` whose whole body throws back what it caught. That is exactly what writing no clause does. Delete it, or
give it work.

```pseudo
// Bad
try {
    ledger.post(entry)
} catch (failure) {
    throw failure   // ← does exactly what writing no catch does
}

// Good: no clause at all
ledger.post(entry)

// Good: or a clause that does something
try {
    ledger.post(entry)
} catch (failure) {
    transaction.rollBack()

    throw failure
}
```

### wrapping-without-cause

A new failure thrown inside a `catch` without the caught one as its cause. Whoever reads the log sees your failure
and nothing of where it began.

```pseudo
// Bad
try {
    gateway.charge(order)
} catch (failure: GatewayTimeout) {
    throw PaymentFailed.for(order)   // ← the timeout that caused it is lost
}

// Good
try {
    gateway.charge(order)
} catch (failure: GatewayTimeout) {
    throw PaymentFailed.for(order, cause: failure)   // ← the cause goes along
}
```

### generic-exception

A throw of the language's catch-all failure. Nobody can catch it without catching everything, and its only content
is a string. Give the failure a type of its own.

```pseudo
// Bad
throw Exception("Order " + id + " not found")   // ← nothing to catch it by, only a string

// Good
throw OrderNotFound.withId(id)
```

### message-at-throw

A named failure whose message is still written as a string at the throw. The same failure then reads differently at
each throw site, and the values involved are lost inside a sentence. Pass the values to a named constructor that
writes the message once.

```pseudo
// Bad
throw OrderNotFound("No order with id " + id + " for customer " + customer.name)
// ↑ the sentence is written here, and again at the next throw

// Good
throw OrderNotFound.forCustomer(id, customer)

class OrderNotFound extends Failure {
    static function forCustomer(id, customer) {
        return OrderNotFound("No order with id " + id + " for customer " + customer.name)
    }
}
```

### sentence-assertion

A test pins a failure's message to a sentence written out in the test. Rewording the message then breaks a test
that was right, and the test says nothing about which failure it was or what it carried. Assert the failure's type
and the values it holds, or compare with the message the failure's own constructor builds.

```pseudo
// Bad
expectMessage("Order 7 was not found.")   // ← breaks when the sentence is reworded

// Good
expectFailure(OrderNotFound)
assertSame(7, failure.orderId)
```

### unchecked-reply

The body of an HTTP reply is read as the answer, and nothing asks whether the server refused. Many clients only fail
when no reply came at all, so an error page or an error message arrives as an ordinary body. Ask for the status first,
or use the client's own call that raises on a refusal.

```pseudo
// Bad
reply = http.get(url)
return reply.json().price   // ← a refusal has a body too, and it is read as a price

// Good
reply = http.get(url)
if (!reply.ok) {
    throw QuoteRefused.withStatus(reply.status)
}
return reply.json().price
```

## In your language

- **PHP.** Named constructors are static factories (`OrderNotFound::withId($id)`); the cause is `previous: $e`.
- **Python.** The factory is a `@classmethod`; the cause is `raise PaymentFailed.for_order(order) from failure`. Never
  `except Exception: pass`.
- **C#.** A static factory on the exception type; the cause is the inner exception (`new PaymentFailed(order, e)`).
  Rethrow with a bare `throw;`, never `throw e;`.
- **TypeScript.** Extend `Error`; the cause is `new PaymentFailed(order, { cause: failure })`.
- **Go.** A failure is a returned `error`. Wrap with `fmt.Errorf("charging order %s: %w", id, err)` so the cause
  stays reachable, and never discard an `err` with `_`.

## Commands

- `{{binary}} judge --skill=shared/exceptions` — find every one of these in the codebase.
- `{{binary}} info <sin>` — what one rule flags, why it is a sin, and the fix. The sins here: `generic-exception`, `message-at-throw`, `rethrown-unchanged`, `sentence-assertion`, `swallow-catch`, `unchecked-reply`, `wrapping-without-cause`.
- `{{binary}} report --detector=<Detector> --reason="…" --best-design="…" --ref=path:line` — the flagged code is CORRECT under the architecture and the rule is wrong. That is the only thing a report claims: a finding you agree with is yours to fix, however far the fix cascades.

## Reference

- [What fires, and why](reference/detectors.md) — the symptom each detector flags, for when you are holding a finding.
