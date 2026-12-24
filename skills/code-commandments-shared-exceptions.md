---
name: code-commandments-shared-exceptions
description: "Read for PHP work or a Code Commandments finding involving Exceptions — fail loud, named, with the cause."
---

# Exceptions — fail loud, named, with the cause

## `generic-exception`

A throw of the language's catch-all failure (`Exception`, `RuntimeException`, `Error`, `RuntimeError`) instead of a named one

Throw a named failure, never the language's catch-all one.

## `rethrown-unchanged`

A `catch` whose whole body throws back the failure it caught: it adds nothing, which is what writing no clause does

Catch a failure only to do something about it: handle it, add what the caller needs, or let it pass by writing no clause.

## `wrapping-without-cause`

A new failure thrown inside a `catch` without the caught one as its cause: the trace of where it started is lost

When wrapping a caught failure, hand the original over as its cause; never drop the trace.
