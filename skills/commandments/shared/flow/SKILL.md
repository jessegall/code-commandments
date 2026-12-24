---
name: commandments-shared-flow
description: "Shaping a function body in any language: an `if` that decides whether the rest runs, an `else` after a branch that already returned, a loop whose whole body sits under one `if`, an if/else-if chain over one value, a ternary inside a ternary, a ternary or `&&` used as a statement, a statement every branch repeats, code after a `return`, or a parameter given a new value. Read this BEFORE writing any of them, and when a flow finding points here."
---

# Flow — guard at the top, keep the body flat

> 🔱 **Load `fix-at-the-source` first — the rule above all.** Every sin is a symptom; trace the value to where it is BORN and fix it there, never where it surfaces. This skill serves that one.

> A function body should read top to bottom, at one level: what cannot go on leaves first, and the work follows flat.
> Read this before you shape a function body in any language, and when a flow finding points here.
> The examples are pseudocode: read them as the language you are writing.
> An arrow in an example (`←` or `↑`) marks the line the lesson is about.

## The principle

**Guard at the top, leave early, keep the body flat.**

A function has two kinds of lines: the checks that decide whether the work happens at all, and the work. Put every
check first, and let each one leave (`return`, `throw`, `continue`, `break`) the moment it fails. What is left is the
work, at the function's own level, with nothing to remember from above.

Three habits follow from it, and every sin below breaks one of them:

1. **A condition that stops the work is a guard, not a wrapper.** Negate it, leave, and write the work after it. Never
   wrap the work in an `if`, and never write an `else` after a branch that already left.
2. **One decision, one construct.** A choice between values is a conditional expression. A choice between actions is an
   `if`. A choice among many cases of one subject is a dispatch (`switch`/`match`, a lookup, or a method each case
   answers). Do not fold several decisions into one expression, and do not spell a dispatch as a chain of `if`s.
3. **A statement is written where it runs, once.** Nothing after the block has left, nothing repeated at the end of
   every branch, and a name keeps the value it was given.

```pseudo
// Bad: the work sits two levels deep, behind conditions the reader has to keep in mind
function ship(order) {
    if (order.isPaid()) {   // ← the work waits behind this check
        if (order.hasStock()) {
            reserve(order)
            dispatch(order)
        } else {
            throw OutOfStock.for(order)
        }
    } else {
        throw Unpaid.for(order)
    }
}

// Good: each check leaves, and the work reads flat
function ship(order) {
    if (!order.isPaid()) {   // ← a guard: it fails, it leaves
        throw Unpaid.for(order)
    }
    if (!order.hasStock()) {
        throw OutOfStock.for(order)
    }

    reserve(order)
    dispatch(order)
}
```

## The sins

### redundant-else

An `else` after a branch that already left. The exit above already says the rest only runs when the condition did not
hold, so the `else` only indents it.

```pseudo
// Bad
if (order.isPaid()) {
    return order.receipt()
} else {   // ← the branch above already returned
    charge(order)
}

// Good
if (order.isPaid()) {
    return order.receipt()
}

charge(order)
```

### loop-inverted-guard

A loop whose whole body is one `if`. Every turn of the loop is pushed a level deep behind a condition. Negate the
condition, `continue`, and the body stays flat.

```pseudo
// Bad
for (line in invoice.lines) {
    if (line.isTaxable()) {   // ← the whole body of the loop sits inside this
        tax = tax + line.tax()
        taxed.add(line)
    }
}

// Good
for (line in invoice.lines) {
    if (!line.isTaxable()) {
        continue   // ← leave this turn early
    }

    tax = tax + line.tax()
    taxed.add(line)
}
```

### deep-nesting

A decision that sits deep inside other decisions. Turn the outer conditions into guards that leave, or move the inner
decision into a function with a name of its own.

```pseudo
// Bad
for (customer in customers) {
    if (customer.isActive()) {
        for (order in customer.orders) {
            if (order.isOverdue()) {
                if (order.total > limit) {   // ← five levels deep
                    escalate(order)
                }
            }
        }
    }
}

// Good: guards in the loop, and the inner decision named
for (customer in customers) {
    if (!customer.isActive()) {
        continue
    }

    escalateOverdue(customer.orders, limit)
}

function escalateOverdue(orders, limit) {
    for (order in orders) {
        if (!order.isOverdue() || order.total <= limit) {
            continue
        }

        escalate(order)
    }
}
```

### subject-ladder · if-else-ladder

A chain of four or more `if`/`else if` rungs that each compare the same subject with a constant. That is a dispatch
written as a ladder. Put the per-case answer on the type, key a lookup by the value, or use a `switch`/`match`.

```pseudo
// Bad
if (status == "draft") {
    label = "Concept"
} else if (status == "sent") {   // ← the same subject, compared again
    label = "Sent"
} else if (status == "paid") {
    label = "Paid"
} else if (status == "void") {
    label = "Cancelled"
}

// Good: the closed set is an enum that answers for each case
enum Status {
    Draft, Sent, Paid, Void

    function label() {
        return match (this) {
            Draft => "Concept"
            Sent  => "Sent"
            Paid  => "Paid"
            Void  => "Cancelled"
        }
    }
}

label = status.label()
```

### nested-ternary

A conditional expression with another inside it: several decisions folded into one expression. One conditional
expression makes one choice. For more, use a `match`/`switch`, a lookup, or a small function whose guards return early.

```pseudo
// Bad
rate = customer.isBusiness() ? (order.isExport() ? 0 : 21) : (order.isBook() ? 9 : 21)
// ↑ three decisions in one expression

// Good
function rateFor(customer, order) {
    if (customer.isBusiness() && order.isExport()) {
        return 0
    }
    if (!customer.isBusiness() && order.isBook()) {
        return 9
    }

    return 21
}
```

### nested-call

A call nested on another call's result: a null-safe call on a call, a call on a row read in the same expression, or
a row read passed straight into another call. Bind the result first: a row read to a variable, and a result that may
be missing to a variable you leave early on. A row and the action on it together are one method that takes the id.

```pseudo
// Bad
ship(parcels.query().findOrFail(id))   // ← the read hides inside the call
parcels.find(id)?.label()              // ← a missing parcel and a label in one expression

// Good
parcel = parcels.query().findOrFail(id)
ship(parcel)
```

### nested-closure

A closure that reads inside out: one kept in a local variable to be called or passed on later, one that holds another
closure, or a loop given a closure as one side of `&&` or `||`. Name the work as a private method, and pass it on as a
first-class callable where a callable is needed.

```pseudo
// Bad
return code != "" && any(codes, fn (known) => known == code)   // ← a loop and its closure inside a condition

// Good
return code != "" && knows(code)

function knows(code) {
    return codes.contains(code)
}
```

### inline-argument

An argument that works something out where it is passed: a call spread over several lines, a call that builds a
string from several values, or a call with arguments inside an argument of a call whose arguments span several
lines. An argument is a value already named. Work it out in a private method named for what it gives back, or in
a local variable, and pass the result. Constants, arrays and new objects list their values and pass.

```pseudo
// Bad
return new Sticker(
    upper(route + "-" + parcel),   // ← work inside an argument
    DEPOT,
)

// Good
return new Sticker(codeOf(parcel, route), DEPOT)
```

### ternary-work

A conditional expression with a branch that does work: a call or a construction with arguments. A conditional
expression chooses between plain values; a choice that does work is a small function, named for what it gives back,
that returns one branch early and then the other. Looking up a text in the language files is no work, also when
the text takes a plain value.

```pseudo
// Bad
target = number == null ? null : messages.inInbox(inbox).withNumber(number).first()   // ← work in a branch

// Good
target = targetFor(number)

function targetFor(number) {
    if (number == null) {
        return null
    }

    return messages.inInbox(inbox).withNumber(number).first()
}
```

### ternary-statement

A conditional expression used as a statement. Nothing reads its value, so it is choosing an action, and an action is
chosen with an `if`.

```pseudo
// Bad
order.isPaid() ? ship(order) : remind(order)   // ← nothing reads the value: this picks an action

// Good
if (order.isPaid()) {
    ship(order)
} else {
    remind(order)
}
```

### short-circuit-statement

A bare `a && b()` or `a || b()` whose value nothing reads. The operator is doing the work of an `if`.

```pseudo
// Bad
order.isPaid() && ship(order)   // ← an if, written as an operator
cache.has(key) || cache.fill(key)

// Good
if (order.isPaid()) {
    ship(order)
}
if (!cache.has(key)) {
    cache.fill(key)
}
```

### unnamed-condition

A condition of three or more parts over two or more objects. The reader has to work out what it decides. Give the
decision a name, on the type that owns it.

```pseudo
// Bad
if (user.isActive() && !user.isSuspended() && order.total < account.limit && account.isOpen()) {
// ↑ four checks over three objects: what is being decided?
    approve(order)
}

// Good
if (account.canPlace(order, user)) {   // ← the decision has a name
    approve(order)
}
```

### duplicated-branch-tail

Every branch ends with the same statement, so it runs whichever way the condition goes. Write it once, after the
conditional.

```pseudo
// Bad
if (order.isExpress()) {
    courier.book(order)
    notify(order.customer)   // ← the last line of this branch
} else {
    post.book(order)
    notify(order.customer)   // ← and of this one
}

// Good
if (order.isExpress()) {
    courier.book(order)
} else {
    post.book(order)
}

notify(order.customer)   // ← once, after the choice
```

### duplicated-branch-head

Every branch starts with the same statement, so it runs whichever way the condition goes. Write it once, before the
conditional. When the statement changes what a condition reads, it has to run after the test, and it stays.

```pseudo
// Bad
if (twoSided) {
    printer.wake()           // ← the first line of this branch
    printer.duplex(copies)
} else {
    printer.wake()           // ← and of this one
    printer.batch(copies)
}

// Good
printer.wake()               // ← once, before the choice
if (twoSided) {
    printer.duplex(copies)
} else {
    printer.batch(copies)
}
```

### unreachable-statement

A statement after one that never completes: a `return`, a `throw`, a `break` or `continue`, an `if` whose every arm
leaves. It can never run. Delete it, or move it above the exit if it was meant to run.

```pseudo
// Bad
function close(account) {
    if (account.hasBalance()) {
        throw BalanceLeft.for(account)
        log("refused to close", account)   // ← never runs: the throw above already left
    }

    return account.closed()
    audit(account)   // ← never runs: it stands after the return
}

// Good
function close(account) {
    if (account.hasBalance()) {
        log("refused to close", account)
        throw BalanceLeft.for(account)
    }

    audit(account)

    return account.closed()
}
```

### reassigned-parameter

A parameter overwritten inside its function. One name then holds the value the caller passed and, later, a different
one. A new value gets a name of its own.

```pseudo
// Bad
function register(name) {
    name = trim(name)   // ← from here on, name is no longer what the caller passed
    name = lowercase(name)

    return Account.named(name)
}

// Good
function register(name) {
    normalised = lowercase(trim(name))

    return Account.named(normalised)
}
```

### non-counting-for

A `for` loop whose step assigns the next item instead of moving a counter: a walk written as a count. Keep `for` for
counting. Walk with a `while`, or better, let the type hand out its own sequence so the caller never holds the cursor.

```pseudo
// Bad
for (node = list.head; node != null; node = node.next) {
// ↑ the step moves to the next item; nothing is counted
    visit(node)
}

// Good
for (node in list.nodes()) {
    visit(node)
}
```

### collection-mutated-while-iterated

A loop that adds to or removes from the very collection it walks. The iterator reads a collection that moved under
it: an error in some languages, skipped items in others. Decide inside the loop and change afterwards.

```pseudo
// Bad
for (session in sessions) {
    if (session.isExpired()) {
        sessions.remove(session)   // ← changes the collection the loop is walking
    }
}

// Good
expired = sessions.filter(session => session.isExpired())

for (session in expired) {
    sessions.remove(session)
}
```

### query-in-loop

A query that runs inside a loop: one query per turn. The code reads as one call, and the work grows with the data.
Ask once, before the loop, for everything the loop needs, and let the loop read what is already in memory. A loop
that turns at most once, over an optional value or with a body that always leaves, asks once already.

```pseudo
// Bad
for (order in orders) {
    customer = customers.find(order.customerId)   // ← one query for every order
    send(order, customer)
}

// Good
customersById = customers.findMany(orders.map(order => order.customerId)).keyBy(customer => customer.id)

for (order in orders) {
    send(order, customersById[order.customerId])
}
```

### inline-throw — in PHP

A `?? throw` fed straight into a call or dereferenced on the same line. The check that stops the method is hidden in
the middle of the work. Guard at the top, then work with the checked value.

```php
// Bad
$total = $this->pricing->totalFor($request->order ?? throw MissingOrder::in($request));
// ↑ the check that stops the method hides inside the call

// Good
$order = $request->order ?? throw MissingOrder::in($request);

$total = $this->pricing->totalFor($order);
```

### csharp-inline-throw — in C#

The same in C#: a `?? throw` inside a call's argument or in front of a member call.

```csharp
// Bad
var total = pricing.TotalFor(request.Order ?? throw MissingOrder.In(request));
// ↑ the check that stops the method hides inside the call

// Good
var order = request.Order ?? throw MissingOrder.In(request);

var total = pricing.TotalFor(order);
```

### single-key-spread

An array spreads a method of its own class that only ever gives one fixed key (`...$this->heading()` where `heading()`
returns `['heading' => …]`). The key the array holds is hidden in another method, and the method hands back a
one-entry array where it means one value. Write the key where the array is built and have the method return the value.
A method a trait or a parent declares keeps its spread: there the key belongs to whoever owns the field.

```pseudo
// Bad
function printed() { return [...this.heading(), dishes: this.dishes] }
function heading() { return [heading: "Menu of " + this.day] }   // ← one fixed key, spread into the caller

// Good
function printed() { return [heading: this.heading(), dishes: this.dishes] }
function heading() { return "Menu of " + this.day }
```

### chain-switch

A method of a fluent class hands back another fluent class (`kitchen.cook("soup").oven().heat(200)`). Halfway
through, the chain changes subject: every call after it acts on the oven, and the reader has to know where the switch
happened. Open the inner subject in a closure that receives it, and return the chain's own subject. A getter that ends
the chain, handing back a value, a row or a list, is not a switch, nor is a new instance of the class's own type.

```pseudo
// Bad
kitchen.cook("soup").oven().heat(200)   // ← the chain is now the oven's

// Good
kitchen.cook("soup").bake(oven => oven.heat(200))   // ← the kitchen stays the subject
```

### flattened-subject

A method of a fluent class carries the name of an inner subject the same class already opens in a closure
(`journal.releaseTurnsOnHost()` beside `journal.onHost(host => …)`). The chain now does the host's work under the
journal's name, and every verb of the host can grow a copy on the journal. Do the work in the closure that opens the
inner subject, through that subject's own method.

```pseudo
// Bad
journal.seed().releaseTurnsOnHost()   // ← the host's verb, flattened into the journal

// Good
journal.seed().onHost(host => host.releaseTurns())
```

### negated-condition

A not in front of a comparison that has an opposite (`! (count < limit)`), or in front of an and/or
(`! (a !== null && a !== "")`). The reader works the negation through in their head; write the condition it comes to.
A comparison flips to its opposite operator; an and/or negates each side and swaps the operator. A not in front of a
type test or a call stays.

```pseudo
// Bad
if (!(count < limit)) { … }                  // ← the reader flips it
if (!(label != null && label != "")) { … }

// Good
if (count >= limit) { … }
if (label == null || label == "") { … }
```

### repeated-leading-condition

Adjacent ifs whose conditions start with the same check (`a && b`, then `a && c`). The check runs once per if, and
the reader compares each condition to see that they share it. Lift it into one outer if and nest the rest of each
condition inside, so the shared case reads as one case. When the first body changes what the check reads, the two
are not the same check, and they stay apart.

```pseudo
// Bad
if (!locker.online && !locker.keypad) { throw Offline() }     // ← the same check starts both
if (!locker.online && locker.keypadCode == code) { return true }

// Good
if (!locker.online) {
    if (!locker.keypad) { throw Offline() }
    if (locker.keypadCode == code) { return true }
}
```

### repeated-if-body

Adjacent ifs that leave the same way: the same throw, the same return, the same continue, each under its own
condition. They are one decision written twice, and the next reason to leave gets a third copy. Join the conditions
with an or and write the body once.

```pseudo
// Bad
if (grams <= 0) { throw OutOfRange() }
if (grams > MAX_GRAMS) { throw OutOfRange() }     // ← the same exit again

// Good
if (grams <= 0 || grams > MAX_GRAMS) { throw OutOfRange() }
```

### decided-condition

A condition that tests again what an if above it already decided by leaving. After `if (!open) { throw … }`, `open`
is true for the rest of the block, so `open && …` below carries a part that cannot be false. Drop the part. When
something between them writes what the test reads, the test is new, and it stays.

```pseudo
// Bad
if (!counter.open) { throw Closed() }
if (counter.open && queue > staff * 4) { return 20 }    // ← open was settled above

// Good
if (!counter.open) { throw Closed() }
if (queue > staff * 4) { return 20 }
```

## In your language

- **Python.** There is no `switch` before `match`; a ladder over one subject becomes a `match`, a dict keyed by the
  value, or a method on an `Enum`. Indentation is the nesting, so every guard that leaves saves a visible level.
- **Go.** The error check is the guard: `if err != nil { return … }` first, then the work at the function's own
  level. Never write the happy path inside `if err == nil { … }`.
- **PHP.** A dispatch on a value is a `match`, or a method on a backed enum.
- **C#.** A dispatch on a value is a `switch` expression; a guard that throws can be `ArgumentNullException.ThrowIfNull`.
- **TypeScript.** A dispatch over a union is a `switch` on its discriminant, or a `Record` keyed by it.

## Commands

- `{{binary}} judge --skill=shared/flow` — find every one of these in the codebase.
- `{{binary}} info <sin>` — what one rule flags, why it is a sin, and the fix. The sins here: `chain-switch`, `collection-mutated-while-iterated`, `csharp-inline-throw`, `decided-condition`, `deep-nesting`, `duplicated-branch-head`, `duplicated-branch-tail`, `flattened-subject`, `if-else-ladder`, `inline-argument`, `inline-throw`, `loop-inverted-guard`, `negated-condition`, `nested-call`, `nested-closure`, `nested-ternary`, `non-counting-for`, `query-in-loop`, `reassigned-parameter`, `redundant-else`, `repeated-if-body`, `repeated-leading-condition`, `short-circuit-statement`, `single-key-spread`, `subject-ladder`, `ternary-statement`, `ternary-work`, `unnamed-condition`, `unreachable-statement`.
- `{{binary}} report --detector=<Detector> --reason="…" --best-design="…" --ref=path:line` — the flagged code is CORRECT under the architecture and the rule is wrong. That is the only thing a report claims: a finding you agree with is yours to fix, however far the fix cascades.

## Reference

- [What fires, and why](reference/detectors.md) — the symptom each detector flags, for when you are holding a finding.
