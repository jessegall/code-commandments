# Settled tests — judge the outcome once the work has finished — what fires, and why

Each row is one rule: the sin's id, the symptom its detector flags, and the detector that flags it. The id is what `{{binary}} info <sin>` takes, and the detector name is what `--detector=` takes if the rule turns out to be wrong.

- **`absence-after-fixed-wait`** — A test asserts that something did not happen after a fixed sleep, with nothing in between to show the work under test has run — `absence-after-fixed-wait`
