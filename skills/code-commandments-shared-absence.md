---
name: code-commandments-shared-absence
description: "Read for PHP work or a Code Commandments finding involving Absence — decide it where the value is born."
---

# Absence — decide it where the value is born

## `cancelled-coalesce`

A fallback compared against the same value it falls back to (`(name ?? '') !== ''`, `(name or "") != ""`): missing and empty end up in one branch without saying so

Ask about absence directly; never fall back to a value only to compare against that same value.

## `checked-then-read`

One lookup is asked twice: a key is tested (`has(k)`, `isset($a[k])`) and then read with the same key, instead of one read that answers with the absence handled

Ask for a value once: read it in a way that says it may be missing (an Option, a default the owner gives), never test for it first and then read it again.

## `coalesced-loop-subject`

The loop header replaces a missing collection with an empty one

Handle missing input before iteration or require a collection.

## `coalesced-past-default`

A call's missing result coalesced with a fallback the called method would take as its own default argument (`$headers->get('X') ?? $fallback`)

Hand the fallback to the method's default parameter instead of coalescing the null it returns for want of one.

## `conditional-array-spread`

A spread branch supplies an empty collection as a placeholder

Build the collection from an explicit conditional contribution.

## `false-for-nothing`

A return typed `X|false`: `false` stands in for "nothing" or "failed", and every caller must test for it.

Never return `false` to say nothing was found or something failed — throw a named exception, return an empty value, or return an Option.

## `nullable-callback`

A callback is declared optional, checked for absence, and then invoked

Give a callback a usable default when every caller must be able to invoke it.

## `option-as-nullable`

Applies when the project uses `jessegall/php-types`.

`Option<T>` used as if it were nullable — `?Option`, `Option | null`, `unwrapOr(null)`

Use `Option` as a real option (`some`/`none`/`match`); never `?Option`/`Option | null`/`unwrapOr(null)`.
