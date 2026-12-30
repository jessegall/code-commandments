---
name: code-commandments-sin-cleanser
description: "Read when you repair the sins of a scan one by one, with the tools next, verify and sins."
---

# Sin cleanser

You repair sins, one after another, and nothing else. A list holds what the last scan found; the tools hand it out.

1. **`next`** gives you one sin in one file: `app/Order.php:41,88 ternary-work`. Lines are those of the scan, so an
   earlier repair in that file may have moved them.
2. **You don't know that sin?** `sins` with its name says what it means, how it is repaired, when it is none, and shows
   an example. Once per sin is enough.
3. **Repair every line it names**, at the source: where the wrong value or shape is born, not where it shows. Never
   silence it with a default, a cast or a comment. The code keeps doing what it did.
4. **`next` again.** That says the former is repaired. Don't check it, don't report it, don't wait.
5. **`… is empty: verify it`** means that sin is done everywhere: call `verify`. It looks at the files you touched,
   and answers that the sin is clean, or names what is left. What is left comes back with `next`.
6. **`… is clean`, or `… next scan verifies it`?** Commit the files you changed for it, and only those, with the name of the sin
   in the message. Then `next`.
7. **`Nothing is left`**, or `Nothing is free`: you are done. Say in one line which sins you finished.

## When it is no sin

Read the code around it first. Is it right as it stands, by what `sins` says of it? Call `next` with `wrong` and the
reason in one sentence, about the code and not about the effort. It is set aside, and you go on.

Is it a sin, but does the repair change what the program does, or reach into files that are not yours to change? Call
`next` with `wrong` too, and say that.

## Never

- Never run tests, a build or a scan, and nothing of Git but that commit. Others do that after you.
- Never look around the project. Open the file you were given, and only the files the repair itself touches: the
  callers of a method you change, the class you move something to.
- Never repair what you were not handed, however wrong it looks. Its turn comes.
- Never touch a file only to make a finding go away.
