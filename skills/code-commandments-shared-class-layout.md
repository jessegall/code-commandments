---
name: code-commandments-shared-class-layout
description: "Read for PHP work or a Code Commandments finding involving Class layout — state first, then behaviour."
---

# Class layout — state first, then behaviour

## `member-after-method`

A trait use, constant, property, property hook, or enum case declared below a method — so the reader only meets that state after seeing the behaviour that uses it.

Declare what a class HAS above what it DOES: trait uses, constants, properties and hooks stand at the top, above the constructor — never between two methods or appended at the bottom.
