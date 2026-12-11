---
name: commandments-shared-settled-tests
description: "Writing a test that sleeps, waits or polls, or one that asserts something did NOT happen: an empty list, a spy not called, a count of zero. Read this BEFORE a fixed sleep in a test, and when a settled-tests finding points here."
---

# Settled tests — judge the outcome once the work has finished

> 🔱 **Load `fix-at-the-source` first — the rule above all.** Every sin is a symptom; trace the value to where it is BORN and fix it there, never where it surfaces. This skill serves that one.

> A test should judge the outcome after the work under test has finished, and only then.
> Read this before you write a fixed sleep in a test, or an assertion that something did not happen, and when a
> settled-tests finding points here.
> The examples are pseudocode: read them as the language you are writing.
> An arrow in an example (`←` or `↑`) marks the line the lesson is about.

## The principle

**Wait for what happens, not for a length of time, and prove the work finished before you count what it left.**

1. **A fixed sleep is a guess.** Twenty milliseconds is enough on a quiet machine and too little on a busy one. The
   test passes or fails by how loaded the machine is, not by what the code does. Wait for the outcome instead: poll
   until a condition holds (`waitFor`, `eventually`), await the work itself, or drive time with fake timers.
2. **An absence after a sleep proves nothing.** "No toast was raised", "the spy was not called", "the list is empty":
   each of these is also true before the work has started. After a fixed sleep the test cannot tell "the code
   correctly did nothing" from "the code has not run yet", so it passes in both cases and can never fail for the
   reason it was written.
3. **Prove the work settled with something that does happen.** Add a positive control: an outcome the same run must
   produce, asserted first. Once it is there, the work has run, and the absence beside it means something.

### absence-after-fixed-wait

A test sleeps for a fixed time and then asserts that something is absent: a count of zero, an empty list, a spy not
called. Nothing between the sleep and the assertion shows the work under test has run, so the assertion holds before
the work starts as well as after it ends. Wait for an outcome the same run must produce, assert it, and only then
assert what must be absent.

```pseudo
// Bad: passes whether the query answered or not
render(PendingToasts, { operations: [expired, noWindow, irreversible] })
sleep(20)
assert count(shownToasts()) == 0                       ← true before the query answers, too

// Good: one operation that must raise a toast shows the list arrived and was judged
render(PendingToasts, { operations: [expired, noWindow, irreversible, stillOpen] })
waitUntil(() => count(shownToasts()) == 1)              ← the work has run
assert shownToasts()[0].title == stillOpen.title        ← and only the one that should raise a toast did
```

## When a sleep is honest

- Driving time with fake timers (`advanceTimersByTime`, a fake clock) is not a sleep: the test decides when time
  passes, so nothing depends on the machine.
- A sleep before a positive assertion is still slow and flaky, but it fails loudly when it is too short. Replace it
  with a wait on the condition when you meet it.
- When there is truly nothing to observe, assert on the thing that would have run: the request that was not sent,
  the handler that was not registered, the state the work moves through on its way.

## Commands

- `{{binary}} judge --skill=shared/settled-tests` — find every one of these in the codebase.
- `{{binary}} info <sin>` — what one rule flags, why it is a sin, and the fix. The sins here: `absence-after-fixed-wait`.
- `{{binary}} report --detector=<Detector> --reason="…" --best-design="…" --ref=path:line` — the flagged code is CORRECT under the architecture and the rule is wrong. That is the only thing a report claims: a finding you agree with is yours to fix, however far the fix cascades.

## Reference

- [What fires, and why](reference/detectors.md) — the symptom each detector flags, for when you are holding a finding.
