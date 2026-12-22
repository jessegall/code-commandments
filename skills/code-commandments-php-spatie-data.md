---
name: code-commandments-php-spatie-data
description: "Read for PHP work or a Code Commandments finding involving Spatie Data — let the class build itself."
---

# Spatie Data — let the class build itself

## `all-nullable-data`

Applies when the project uses `spatie/laravel-data`.

All-nullable "god" DTO — every field `?T`/defaulted (type doesn't tell the truth)

Use non-nullable types for values the class guarantees. Use `T|Optional = new Optional()` for omitted fields in any Data class. A single required nullable value can carry an explicit state, such as clearing a selection. Give empty filters, collections, or money breakdowns a typed identity where one exists.

## `data-collection-type`

Applies when the project uses `spatie/laravel-data`.

A `Data` property is TYPED as `DataCollection` — it should be `array` (or `Collection`) with `#[DataCollectionOf(X)]`; the `DataCollection` type emits malformed TypeScript and skips element-typed hydration

Never type a `Data` property as `DataCollection`. Type it `array` (preferred) or `Collection` and add `#[DataCollectionOf(X::class)]` — element typing drives hydration, nested validation, and clean TypeScript.

## `data-method-hint-collision`

Applies when the project uses `spatie/laravel-data`.

`@method` tag that re-declares a real method (names the concrete factory, not the magic `from`/`collect`)

A `@method` hint must name the magic `from`/`collect`, never re-declare a real method (no IDE collision).

## `dto-named-data`

Applies when the project uses `spatie/laravel-data`.

A Spatie `Dto` whose name ends in `Data`

A `Data` suffix says the values leave the server or are stored; a `Dto` does neither, so its name never ends in `Data`.

## `hook-missing-computed`

Applies when the project uses `spatie/laravel-data`.

A get-only property HOOK on a `Data` class lacks `#[Computed]` — Spatie reads the virtual property as a hydration INPUT, expects it in `::from()`, and crashes or silently drops it

Mark every get-only property hook on a `Data` class `#[Computed]`, so Spatie treats it as an output-only computed value, not a required hydration input.

## `mutable-dto-property`

Applies when the project uses `spatie/laravel-data`.

A property of a Spatie `Dto` that is not `readonly`

A `Dto` never leaves the server and is never changed: every property, promoted or declared in the body, is `readonly`.

## `null-to-optional-map`

Applies when the project uses `spatie/laravel-data`.

A producer hand-maps null→`new Optional` — `$x === null ? new Optional : Foo::from($x)` or `expr() ?? new Optional` — instead of one named factory (Spatie's `optional()` maps null→null, the opposite of what a `T|Optional` slot needs)

Map an absent value onto `Optional` in ONE named factory, not a ternary at every producer. Use the scaffolded `optionalOrMissing()` (null → `new Optional`, else `::from`), the omit-from-wire counterpart to Spatie's `optional()`.

## `prefer-optional-create`

Applies when the project uses `spatie/laravel-data`.

A raw `new Optional` is constructed in a runtime expression where Spatie's built-in `Optional::create()` factory reads clearer

Use `Optional::create()`, not `new Optional`, everywhere a static call is legal — a parameter/property default must stay `new Optional` (a factory call is illegal there), everywhere else prefer the factory.

## `readonly-data-body-property`

Applies when the project uses `spatie/laravel-data`.

A `readonly` property declared in the body of a Spatie `Data` or `Resource`

Spatie fills a `Data` or `Resource` body property after construction, and skips a `readonly` one without a word: only a promoted constructor parameter may be `readonly`.
