---
name: code-commandments-shared-documentation
description: "Read for PHP work or a Code Commandments finding involving Documentation — say only what the code cannot."
---

# Documentation — say only what the code cannot

## `archaeology-comment`

A comment narrates the history of the code

Explain why the code is written this way today.

## `bloated-docblock`

A type has several paragraphs of description

Keep the type description short.

## `ceremony-docblock`

A doc comment repeats the function signature

Keep documentation for information the signature does not already say.

## `inline-docblock`

A docblock whose delimiter shares a line with its text — a one-liner, or a block that opens or closes next to content

Write a docblock as a block: the opening delimiter on its own line, one star per line of content, the closing delimiter on its own line.

## `long-comment`

A doc comment runs past three lines of prose

A doc comment says what the code is for in one or two lines, three at most; what needs more belongs in a document.

## `narrated-steps`

A comment narrates the steps the code takes

A comment says what the code is for, never the steps it takes; the code already says those.

## `negative-space-comment`

A comment defends the code against an assumption the reader has no reason to make

Say what the code does.

## `restated-comment`

A comment repeats the words of the statement it documents

Give the statement clear names and let it speak for itself.

## `stacked-docblock`

Several doc comments describe one declaration

Keep one doc comment per declaration.
