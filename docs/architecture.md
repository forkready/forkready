# Architecture

`forkready` reads which Stellar SDK a project installs and compares it with what a network upgrade needs. This page shows how, for people who want to change it.

## One project from start to end

```mermaid
sequenceDiagram
    participant C as cmd/forkready
    participant G as collector
    participant L as lockfile
    participant D as decider
    C->>G: Get(project)
    G-->>C: file name and content
    C->>L: Versions(file, SDK names)
    L-->>C: every installed version
    C->>D: Decide(rules, versions)
    D-->>C: result and reason
```

## The parts

| Package | Main types and functions | May use the network |
|---|---|---|
| `rules` | `Load`, `Rules`, `SDK`, and one JSON file for each upgrade | No |
| `internal/collector` | `Collector.Get` | Yes, for a GitHub project |
| `internal/lockfile` | `Names`, `Versions` | No |
| `internal/version` | `Parse`, `Compare` | No |
| `internal/decider` | `Decide`, `Finding`, `Result` | No |
| `internal/report` | `Text`, `JSON` | No |

The collector returns the file name together with the content. The name tells `lockfile` which reader to use.

## How a result is chosen

| What was found | Result |
|---|---|
| A version that cannot be read | `unknown` |
| No Stellar SDK | `unknown` |
| Every version is new enough | `appears ready` |
| Every version is too old | `appears not ready` |
| Some old, some new | `unknown`, because the file does not say which one the app uses |

A file that is missing or cannot be downloaded also gives `unknown`.

Exit codes: `0` every project appears ready, `1` at least one appears not ready, `2` wrong usage or at least one unknown.

## What must stay true

- Results always say "appears". Public code can differ from what a team runs.
- Only `decider.Decide` chooses the result from versions.
- Every rule file names its official source.
- The tool never runs a project's code and never installs anything.

## Where to change things

| Task | Files |
|---|---|
| Add an upgrade | A new `rules/protocol-N.json` with its source, then `Latest` in `rules/rules.go`, which is the default |
| Read another lock file | A reader in `internal/lockfile`, its name in `Names`, and a small real file as a test |
| Add a project to the list | `projects.txt` |
| Read from somewhere other than GitHub | `internal/collector` |
| Add an output format | `internal/report`, then a flag in `cmd/forkready/main.go` |

## Before you change a rule

The sections "What must stay true" and "When something fails" describe promises to users. If your change breaks one of them, open an issue first so that we can discuss it.
