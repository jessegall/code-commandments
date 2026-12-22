---
name: code-commandments-shared-method-mood
description: "Read for PHP work or a Code Commandments finding involving Method mood — a command is an order, a predicate is a question."
---

# Method mood — a command is an order, a predicate is a question

## `guard-not-named-assert`

A method whose only job is to throw when something does not hold, named as a requirement or a check (require, ensure, check, guard, refuse, verify) rather than an assertion

A method that only throws when something does not hold is named assert<What>: assertStarted(), not requireStarted() or ensureStarted().

## `narrated-command`

A command named in the third person — `hides()`, `entersTestMode()` — where a call is an order, not a description of one

Name a command in the imperative: `hide()`, `enterTestMode()`, `openFor(\$user)` — never the third-person `hides()`, and never a participle.
