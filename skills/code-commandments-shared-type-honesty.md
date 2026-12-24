---
name: code-commandments-shared-type-honesty
description: "Read for PHP work or a Code Commandments finding involving Type honesty — what the code declares is what it does."
---

# Type honesty — what the code declares is what it does

## `untyped-class-constant`

Applies when the project uses `php 8.3 or later`.

A class constant declared without a type

Every class constant declares its type: `public const int MOST = 5;`, never `public const MOST = 5;`.
