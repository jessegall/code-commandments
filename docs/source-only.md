# Checking PHP from its source alone

`commandments check-source <project> --changes=FILE` checks changed PHP files without running any code of the project.
It is for a program that checks a project it does not trust, such as the agent journal.

- It never looks for or loads the project's autoloader, installs nothing, and reads neither the project's settings nor
  its own rules in `.commandments`.
- It needs PHP on the PATH, which runs only the reader that ships with this program.

## What to check

`FILE` holds the changed files, their paths relative to the project, and the first and last line of each changed part.
Without `lines` the whole file is checked.

```json
[{"path": "app/Order.php", "lines": [[3, 9], [20, 20]]}, {"path": "app/Invoice.php"}]
```

## The rule set

Every shipped PHP rule that answers from one file. The others are skipped, each with its reason:

| Reason | Meaning |
|---|---|
| `reads-beyond-one-file` | The rule needs the whole project to answer. |
| `package-not-required` | The rule is about a package the project does not have. |
| `rule-failed` | The rule broke during this run, so the report is incomplete. |

Classes of packages are not read. A rule that would excuse a method because a package's interface fixes its shape
cannot do so here.

## The report

One JSON object on standard output, for every run that could start, also when nothing is found:

| Field | Holds |
|---|---|
| `version` | The version of this shape, now 1. |
| `checker`, `revision` | The release of the program, and the commit it was built from when the build recorded it. |
| `mode` | `source-only`. |
| `outcome` | `findings` when there are any, else `incomplete` when `complete` is false, else `passed`. |
| `complete` | Whether every file asked for and every rule of the set was checked. It can be false beside findings. |
| `rules` | `checked`, the names, and `skipped`, each a `rule` and a `reason`. |
| `files` | `checked`, the paths, and `unchecked`, each a `path` and a `reason`: `file-missing`, `file-not-php`, `file-unreadable` or `file-outside-project`. |
| `findings` | Each a `rule`, `path`, `line` and `text`. |

The exit code is 0 for a complete report, whatever it found, and 3 for an incomplete one. With any other code there is no
report.
