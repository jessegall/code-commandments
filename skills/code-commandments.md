---
name: code-commandments
description: "Read when starting work on code or responding to a Code Commandments finding in Agent Journal."
---

# Code Commandments

Agent Journal runs the check after edits or when the owner starts it. It reads PHP, Vue, TypeScript, Python, C# and Go, in the folders the project's `.commandments/config.json` names under `paths` and without those it names under `exclude`. A rule for a package applies when the project declares the dependency.

A finding says what is wrong and how it is repaired. Load the skill for the PHP code you are about to write or the rule reported by the check. When a finding points to a symptom, trace the value or contract to its source and fix it there.

## PHP skills

- `code-commandments-shared-flow` — Flow — guard at the top, keep the body flat
- `code-commandments-shared-absence` — Absence — decide it where the value is born
- `code-commandments-shared-exceptions` — Exceptions — fail loud, named, with the cause
- `code-commandments-php-spatie-data` — Spatie Data — let the class build itself
- `code-commandments-php-laravel-idioms` — Laravel idioms — typed access, injected deps, behaviour on the model
- `code-commandments-shared-documentation` — Documentation — say only what the code cannot
- `code-commandments-shared-class-layout` — Class layout — state first, then behaviour
- `code-commandments-shared-method-mood` — Method mood — a command is an order, a predicate is a question
- `code-commandments-shared-type-honesty` — Type honesty — what the code declares is what it does
- `code-commandments-shared-dependencies` — Dependencies — point one way, through contracts at the boundary
- `code-commandments-shared-settled-tests` — Settled tests — judge the outcome once the work has finished
