# forkready

**Shows which Stellar projects appear ready for the next network upgrade, before it happens.**

[![CI](https://github.com/forkready/forkready/actions/workflows/ci.yml/badge.svg)](https://github.com/forkready/forkready/actions/workflows/ci.yml) [![Malware check](https://github.com/forkready/forkready/actions/workflows/malware.yml/badge.svg)](https://github.com/forkready/forkready/actions/workflows/malware.yml) ![Status](https://img.shields.io/badge/status-early%20version-yellow.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** the first version checks JavaScript and TypeScript projects from the command line. The board is online at **[forkready.github.io/web](https://forkready.github.io/web/)**, renewed every day.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [Quick start](#quick-start) · [How it works](#how-it-works) · [Results](#what-the-results-mean) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

Stellar improves its network through protocol upgrades. Validators vote, and on a set date the rules change for everyone. An app built with an older SDK may not understand the new data and can stop working.

Even experienced teams are caught:

- Around Protocol 30, the Stellar Development Foundation's own [Lab service returned errors](https://github.com/stellar/laboratory-backend/pull/99) on testnet.
- After an earlier upgrade, another team reported that its [price data froze for six days](https://github.com/rumblefishdev/stellar-prices-api/issues/404).

Each team can check its own project. Nobody can easily see the whole picture: how much of the ecosystem is ready, and who still needs a reminder.

## The solution

`forkready` reads the lock file of each project, finds which Stellar SDK version is installed, and compares it with the version Stellar lists for an upgrade. One command can check many projects. The [public board](https://forkready.github.io/web/) shows the result for the projects in our list.

## Who it is for

| Person | Question it answers |
|---|---|
| Project team | Are we ready, and what exactly must we update? |
| Validator | Is the ecosystem ready enough to vote yes? |
| Wallet or exchange | Will the services we depend on survive the upgrade? |

## Quick start

You need [Go](https://go.dev/dl/) 1.25 or newer. No account or key is needed.

```bash
git clone https://github.com/forkready/forkready
cd forkready
go run ./cmd/forkready check --sample
```

`--sample` uses invented projects, offline:

```text
Protocol 30 (on mainnet since 2026-11-23)
  example-wallet: appears ready
    @stellar/stellar-sdk 17.4.0
  example-indexer: appears not ready
    @stellar/stellar-sdk 16.4.1, older than 17.3.0
  example-exchange: unknown
    several versions are installed, and the file does not say which one is used: @stellar/stellar-sdk 17.5.0; @stellar/stellar-sdk 14.2.0, older than 17.3.0
  example-website: unknown
    no Stellar SDK was found in the lock file
1 appear ready, 1 appear not ready, 2 unknown
Versions from https://developers.stellar.org/docs/networks/software-versions
```

Check your own project, or a public one:

```bash
go run ./cmd/forkready check ../my-project
go run ./cmd/forkready check stellar/laboratory
go run ./cmd/forkready check --list projects.txt
```

Add `--json` for output another program can read. `--protocol` chooses the upgrade. Flags go before projects.

| Exit code | Meaning |
|---|---|
| 0 | Every project appears ready |
| 1 | At least one project appears not ready |
| 2 | Wrong usage, or at least one result is unknown |

## How it works

```mermaid
flowchart LR
    A[Project list] --> B[collector<br/>get the lock file]
    B --> C[lockfile<br/>find SDK versions]
    D[rules<br/>first version listed] --> E[decider<br/>compare]
    C --> E
    E --> F[Text or JSON]
```

| Part | Job | Input | Output |
|---|---|---|---|
| `collector` | Get the lock file | Folder or GitHub repository | File contents |
| `lockfile` | Find installed versions | `pnpm-lock.yaml`, `package-lock.json`, `yarn.lock` | SDK name and versions |
| `rules` | Hold what each upgrade needs | One data file per upgrade | First listed version, with its source |
| `decider` | Compare, without using the network | Versions and rules | One result with its reason |
| `report` | Print the answer | Results | Text or JSON |

### Decisions and why

- **Prefer lock files.** `package.json` may say `^17.0.0`, which allows many versions. The lock file says which one was installed.
- **Upgrade rules are data, not code.** A new upgrade should need a new file with sources, not a new release.
- **The first listed version is enough.** Stellar often lists newer versions later. Asking for the newest would call projects unready that already understand the protocol.
- **Mixed copies mean unknown.** A project can install one SDK itself and an older one through another package. The file does not say which one the app uses, so we do not guess.
- **Reuse where it helps.** Good single-project scanners exist. If you maintain one, we would like to share rules and test files with you.

## What the results mean

| Result | Meaning |
|---|---|
| appears ready | Every installed copy is at least the first version Stellar lists for the protocol |
| appears not ready | Every installed copy is older |
| unknown | No SDK or lock file was found, or some copies are new enough and some are not |

"Appears not ready" does not mean that an app is broken. An app that never meets the new kinds of data can go on working with an older SDK.

We say **appears** on purpose. A team may run something different from what it has published. The board will never be a list for shaming people. [projects.txt](projects.txt) says how projects are chosen, and the result plays no part in it. Any team can correct its entry, and we aim to contact teams before a deadline.

## What works and what does not

| Works now | Not yet |
|---|---|
| `pnpm-lock.yaml`, `package-lock.json` and `yarn.lock` | Bun, Rust, Go and Python |
| Folders and public GitHub repositories | Lock files outside the main folder |
| Protocol 30 | Earlier and later protocols |
| Text and JSON output | Reminders for teams |

## Project structure

```text
cmd/forkready/        command line and exit codes
rules/                one JSON file for each protocol upgrade
internal/collector/   gets a lock file from a folder or GitHub
internal/lockfile/    one reader for each kind of lock file
internal/version/     compares version numbers
internal/decider/     chooses the result (no network)
internal/report/      text and JSON
internal/sample/      invented projects
projects.txt          public projects to check
```

The code uses only Go's standard library.

[docs/architecture.md](docs/architecture.md) explains how the parts work together, what happens when something fails, and which files to change for common tasks.

## Tests

```bash
go vet ./...
go test -race ./...
```

Tests use small files and a local web server. On `main`, GitHub also reads two real repositories.

## Roadmap

| Stage | Work |
|---|---|
| 1. One project (done) | JavaScript lock files and one upgrade rule |
| 2. More languages | Rust, Go and Python |
| 3. Twenty projects (done) | A project list with a way to correct entries |
| 4. The board | [Public website](https://github.com/forkready/web) |
| 5. Reminders | Tell teams that ask for it before each vote |

## Similar work

[stellar-p30-check](https://github.com/Protocol-30/stellar-p30-check), [Stellar Upgrade Radar](https://github.com/UprarLabs/stellar-upgrade-radar) and [ForgeCheck](https://github.com/SoraForge/ForgeCheck) check one project in depth. `forkready` looks at many projects together and checks only the SDK version. If you maintain one of these tools and would like to work together, please open an issue.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. In short: pick an open issue, say you are taking it, keep the pull request to that one issue, and include a test.

We plan to apply to the [Stellar Wave on Drips](https://www.drips.network/wave/stellar), where contributors earn points for finished issues. **This repository is not listed there yet.** Until it is, contributions are welcome but earn no Drips points.

## Security

Please do not open a public issue about a security problem. [SECURITY.md](SECURITY.md) explains what to do.

## Related projects

This is one of six open-source projects that help people check whether the Stellar software they depend on is safe. Each one works alone.

| Project | Problem it looks at |
|---|---|
| [impostorwatch](https://github.com/impostorwatch/impostorwatch) | Fake packages that imitate official ones |
| [auditmatch](https://github.com/auditmatch/auditmatch) | Audited code that changed after the audit |
| [domainwarden](https://github.com/domainwarden/domainwarden) | Project websites taken over by attackers |
| [ledgersentry](https://github.com/ledgersentry/ledgersentry) | Ledger data that no longer adds up |
| [contractcontact](https://github.com/contractcontact/contractcontact) | Contracts with no way to reach their owner |

## License

[Apache License 2.0](LICENSE)
