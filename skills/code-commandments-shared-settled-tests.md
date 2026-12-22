---
name: code-commandments-shared-settled-tests
description: "Read for PHP work or a Code Commandments finding involving Settled tests — judge the outcome once the work has finished."
---

# Settled tests — judge the outcome once the work has finished

## `absence-after-fixed-wait`

A test asserts that something did not happen after a fixed sleep, with nothing in between to show the work under test has run

Wait for an outcome the same run must produce, assert it, and only then assert what must be absent.
