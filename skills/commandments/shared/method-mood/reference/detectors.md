# Method mood — a command is an order, a predicate is a question — what fires, and why

Each row is one rule: the sin's id, the symptom its detector flags, and the detector that flags it. The id is what `{{binary}} info <sin>` takes, and the detector name is what `--detector=` takes if the rule turns out to be wrong.

- **`bare-state-predicate`** — A `bool` about the object's own state named as a bare verb — `binds()`, `spins()` — where a question belongs — `bare-state-predicate`
- **`guard-not-named-assert`** — A method whose only job is to throw when something does not hold, named as a requirement or a check (require, ensure, check, guard, refuse, verify) rather than an assertion — `guard-not-named-assert`
- **`narrated-command`** — A command named in the third person — `hides()`, `entersTestMode()` — where a call is an order, not a description of one — `narrated-command`
