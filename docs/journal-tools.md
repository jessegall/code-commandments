# The tools an agent gets in Agent Journal

`manifest.json` gives agents the tools `check`, `next`, `verify` and `sins`, and brings the profile Sin cleanser, an
agent that only repairs.

`manifest.json` also names `rules/rules.json`, which says for the page with findings what each rule means and how a
finding is repaired, with an example of both, for every language. It is made from the rules and their lessons at every
release.

## Pick the folders of a new project

`commandments detect-folders --json <project>` says which folders of a project to check and which to leave out, so a
project starts with a config that fits it:

```json
{"paths": ["app", "domain", "resources/js"], "exclude": ["**/migrations", "**/tests", "**/vendor"]}
```

- It writes nothing, and needs neither Git nor a network. Standard output holds only that object; any exit code but 0
  means there is no answer.
- `paths` holds the project's own source in every language: the folders its `composer.json` names, and every other
  folder with code, each as short as it can be. Folders of docs, examples, scripts and tools are not in it.
- `exclude` holds what this project really has of tests, libraries, build output, generated files and migrations.
- Both lists are empty for a project without code yet. Ask again later, and write no config.
- A list that the project's `.commandments/config.json` already names is answered as it stands there.
  With `--fresh` the command looks at the project itself all the same: that is what the button in the journal runs.

## Work off the sins of a scan

- `commandments next --list=FOLDER --report=FILE --agent=NAME [--at-work=NAMES] [--wrong=REASON]` hands out one sin in one
  file, as `app/Order.php:41,88 ternary-work`. Asking again says the one before is repaired; `--wrong` sets it aside.
- `commandments verify <project> --list=FOLDER --report=FILE --agent=NAME [--sin=NAME] [--project=NAME]` looks again at the
  files repaired for one sin, by that sin alone. A sin whose rule reads the whole project is left to the next scan.
- `commandments sins --list=FOLDER` names what is left; `commandments sins <sin>…` explains those sins whole.

`FOLDER` holds one list per project, replaced when `FILE` holds the report of a newer scan. A sin and a file belong to one
agent at a time. What was set aside stays aside for as long as a scan finds that same `id`.

## Check the code

`commandments check <project> [--changes=FILE] [--sin=NAME] [--project=NAME] [--progress]` judges the whole project with the rules its config turns on.

- It writes nothing in the project. What it remembers goes in `$XDG_CACHE_HOME/code-commandments`, or `~/.cache` without
  that variable. A cache of another release may stay: each release reads only what it can use of it.
- With `REPORT` in the environment, the report of a whole project is also written to the file it names, where `next`,
  `verify` and `sins` read it. A check of changed files leaves that file alone.
- `--sin=NAME` judges by the named rules alone, repeated or comma-separated, and the report names no other rule. Most rules
  then read only the changed files and what those read. A name that no turned-on rule carries is an error.
- Each finding has an `id`, made of its rule, its path, the code of its line and a number for equal ones. It stays the same
  when other lines move. Repairing one of several equal findings gives the highest number up, and changing the line
  itself gives a new id.
- What it remembers goes by the contents of the files and their paths inside the project, never by their times. `--project=NAME`
  names the project, so a copy in another folder uses the same memory; without it the folder is the name.
  What no run used for 24 hours is forgotten: `COMMANDMENTS_CACHE_HOURS`, or `cache_hours` in the config, says otherwise.
- The folders come from the project's own `.commandments/config.json`, for every language: `paths` is what is judged and
  `exclude` what is left out, both with wildcards, such as `modules/*/src` and `**/tests`. It reads that file in a folder
  without Git too.
- When the config names no `paths`, it finds the folders itself. It needs neither `vendor` nor `node_modules`; with
  them it knows more types. PHP loads the project's autoloader when there is one, so run it where that is safe.
- `FILE` names the changed files, as in [Checking PHP from its source alone](source-only.md). The whole project is read,
  and only findings on those files and lines are reported.
- An empty `--changes=` is the whole project too, and a `FILE` that holds an empty list is a change with nothing to
  check, which finds nothing.
- Its progress comes as plain lines on standard error. With `--progress` it comes as the sequence terminals know for it:
  `ESC ] 9 ; 4 ; 1 ; 45 BEL` is busy at 45 percent, `3;0` busy without a number yet, and `0;0` done, each on a line
  of its own. It counts the files that are read and then the rules that are done, at most once a second, and never goes
  back. The last thing on standard output is one line of JSON.

The report is the one of `check-source`, with these differences:

| Field | Holds |
|---|---|
| `mode` | `project`. |
| `rules.skipped` | Each a `rule` and a `reason`: `package-not-required`, `turned-off` or `rule-failed`. |
| `files` | Only of a check with `--changes`. A file that the config leaves out, or that no rule reads, is in neither list. |
| `languages` | Each a `language`, the `files` read and the ones `unread`, with a `reason` when it could not read them all: `language-unavailable` when nothing here can read the language, `file-unreadable` for a broken file. |

The exit code is 0 for a complete report, whatever it found, and 3 for an incomplete one.

## Report a finding that is wrong

`commandments report draft --from=FILE [--files=FOLDER]` writes a report and sends nothing. The agent never copies code:
it names the lines, and the tool reads them.

```json
{
  "rule": "RedundantElseDetector",
  "message": "The text of the finding, as the check gave it",
  "wrong": "What is wrong about the finding",
  "expected": "What the rule should have done",
  "why": "Why that is right",
  "places": [{"file": "app/Order.php", "from": 12, "to": 20}]
}
```

`FOLDER` holds the named files at their own paths, and beside them `.commandments/config.json`, `composer.json`,
`package.json`, `pyproject.toml` and `go.mod` when the project has them. Without it the project itself is read.

**What it refuses:** a place outside the project or behind a link that leads out of it, files that hold keys by their
nature such as `.env`, a file over 200 KB, more than 5 files, code it cannot read, and a report over 20,000 characters. Then there is no report
at all: the reason is on standard error, and the exit code is 2.

**What it hides:** keys and passwords, connection details, email addresses, web addresses and hosts, IP addresses,
folder paths, names of people, long numbers, and the names of the project and its company. It finds them in code, in
comments and in what the agent wrote, also when one is split over two strings or two lines. Each becomes a neutral word
that keeps the code valid, the same one everywhere in the report. In doubt it hides.

The names come from the project's manifests, its folder and its Git remote, or from `JOURNAL_PROJECT_NAMES`: a JSON list
of names, such as `["acme/shop"]`, for a folder that holds no more than the named files.

**What it answers:** one JSON object on standard output.

| Field | Holds |
|---|---|
| `title`, `body` | The issue, exactly as it would be public. |
| `stillFound` | Whether the rule gives its finding on exactly the code in the text. |
| `masked` | What was hidden: each the `kind`, the text it was `in` and the `line`. It is for the agent, not for the issue. |
| `notes` | What to look at before it is sent, such as names the tool could not know. |
