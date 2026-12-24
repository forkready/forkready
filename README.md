# forkready

**Shows which Stellar projects appear ready for the next network upgrade, before it happens.**

![Status](https://img.shields.io/badge/status-design%20stage-orange.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** design stage. There is no working code yet. We also want to speak with the teams behind the closest existing tools before we build.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [How it will work](#how-it-will-work) · [Results](#what-the-results-will-mean) · [Try it by hand](#try-the-idea-by-hand) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

Stellar improves its network through protocol upgrades. Validators vote, and on a set date the rules change for everyone. An app built with an older SDK may not understand the new data and can stop working.

Even experienced teams are caught:

- Around Protocol 30, the Stellar Development Foundation's own [Lab service returned errors](https://github.com/stellar/laboratory-backend/pull/99) on testnet.
- After an earlier upgrade, another team reported that its [price data froze for six days](https://github.com/rumblefishdev/stellar-prices-api/issues/404).

Each team can check its own project. Nobody can easily see the whole picture: how much of the ecosystem is ready, and who still needs a reminder.

## The solution

`forkready` will read the public code of many Stellar projects, find which SDK version each one uses, compare it with the version the next upgrade needs, and show the result on one board.

```text
Example of the planned output. The projects are invented.

Protocol NN readiness
  example-wallet     appears ready       stellar-sdk 17.1.0
  example-indexer    appears not ready   go-stellar-sdk 0.4.0, needs 0.6.0
  example-dex        unknown             no lock file found
```

## Who it is for

| Person | Question it answers |
|---|---|
| Project team | Are we ready, and what exactly must we update? |
| Validator | Is the ecosystem ready enough to vote yes? |
| Wallet or exchange | Will the services we depend on survive the upgrade? |

## How it will work

```mermaid
flowchart LR
    A[Project list] --> B[collector<br/>read public dependency files]
    B --> C[detector<br/>find SDK and version]
    D[Upgrade rules<br/>smallest version needed] --> E[decider<br/>compare]
    C --> E
    E --> F[Report and board]
```

| Part | Job | Input | Output |
|---|---|---|---|
| `collector` | Fetch public dependency files | Repository address | File contents |
| `detector` | Find Stellar SDKs and versions | `package-lock.json`, `Cargo.lock`, `go.mod` | SDK name and version |
| `rules` | Hold what each upgrade needs | One data file per upgrade | Smallest version, with its source |
| `decider` | Compare, without using the network | Versions and rules | One result with its reason |
| `report` | Print the answer | Results | Text or JSON |

### Decisions and why

- **Prefer lock files.** `package.json` may say `^17.0.0`, which allows many versions. The lock file says which one was installed.
- **Upgrade rules are data, not code.** A new upgrade should need a new file with sources, not a new release.
- **Reuse before writing.** Good single-project scanners exist. If one can be used inside `forkready`, we will use it and send improvements back.

## What the results will mean

| Result | Meaning |
|---|---|
| appears ready | The public code uses a new enough version |
| appears not ready | The public code uses a version that is too old |
| unknown | The version could not be found |

We say **appears** on purpose. A team may run something different from what it has published. The board will never be a list for shaming people. Any team can correct its entry, and we aim to contact teams before a deadline.

## Try the idea by hand

You can check one public JavaScript project yourself. Replace `<OWNER>` and `<REPO>`:

```bash
curl -s https://raw.githubusercontent.com/<OWNER>/<REPO>/HEAD/package.json | grep -i stellar
```

Then compare the version with the [software versions Stellar publishes](https://developers.stellar.org/docs/networks/software-versions) for each protocol. Now imagine doing that for a hundred projects before every vote.

## First version

It is finished when all of these are true:

- [ ] One command checks one public repository.
- [ ] It understands `package-lock.json` first; other files follow as separate issues.
- [ ] Tests cover ready, not ready, no Stellar SDK, and an unreadable file.
- [ ] It runs on saved sample projects without a network or a GitHub key.
- [ ] Each upgrade rule links to an official source.

Planned layout:

```text
cmd/forkready/        command line
internal/collector/   fetch public files
internal/detector/    one reader per file type
internal/rules/       load upgrade rules
internal/decider/     compare versions
internal/report/      text and JSON
rules/                one data file per protocol upgrade
testdata/             saved sample projects
```

Planned language: Go.

## Roadmap

| Stage | Work |
|---|---|
| 0. Talk first | Contact the teams behind similar tools |
| 1. One project | JavaScript lock files and one upgrade rule |
| 2. More languages | Rust, Go and Python |
| 3. Twenty projects | A project list with a way to correct entries |
| 4. The board | [Public website](https://github.com/forkready/web) |
| 5. Reminders | Tell teams that ask for it before each vote |

## Similar work

[stellar-p30-check](https://github.com/Protocol-30/stellar-p30-check), [Stellar Upgrade Radar](https://github.com/UprarLabs/stellar-upgrade-radar) and [ForgeCheck](https://github.com/SoraForge/ForgeCheck) check one project at a time. `forkready` aims to show many projects together. If one of these teams would like to build the board with us, please open an issue.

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
