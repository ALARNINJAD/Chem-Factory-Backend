---
name: readme-writer
description: Write or improve the main README.md for a software project or repository. Use this whenever the user asks for a README, "main readme", project documentation landing page, repo overview, or wants an existing README rewritten, tightened, or brought up to date, even if they don't say "README" explicitly (e.g. "document this repo", "write the project intro", "how should I describe this project on GitHub"). Works from uploaded code, a file tree, config files, or a description of the project.
---

# README Writer

A main README is the front door of a repository. A reader arrives with one question: "what is this, and can I get it running?" Everything in the file should serve that, in that order. Write for the person who has never seen the project, not for the team that built it.

## Workflow

1. **Gather facts before writing.** Look at what is available: uploaded files, a file tree, `package.json` / `go.mod` / `pyproject.toml` / `Cargo.toml`, `Makefile`, `docker-compose.yml`, CI config, `.env.example`, existing docs, entrypoints. Real commands and real env var names come from these files. Never invent a command, flag, port, or env var; if it can't be verified, leave a clearly marked `TODO:` or ask.
2. **Ask only what can't be found.** At most a few short questions, and only for things that change the README materially: who the audience is (public open source, internal team, portfolio), the license, and anything the code can't tell you (the "why"). If the user wants a draft now, write it with `TODO:` markers instead of stalling.
3. **Pick the right size.** A small library needs a short README. A multi-service system needs more structure and should link out to `docs/` for depth rather than growing a 600-line file. The main README gives orientation and the fastest path to running; details live elsewhere and get linked.
4. **Draft, then verify.** Re-read the draft as a newcomer: can they run it using only the Quick start? Do the commands match the repo? Cut anything that is filler.
5. **Deliver as `README.md`.** Save to `/mnt/user-data/outputs/README.md` and present it. If updating an existing README, preserve what is accurate and still useful (badges, license text, contributor notes) and say what changed.

## Structure

Use this order. Drop sections that don't apply instead of filling them with placeholder text.

```markdown
# Project Name

One-sentence description: what it does and for whom.

[badges: build, version, license — only ones that actually exist]

## Overview
2-4 sentences. The problem, the approach, what makes it different.
Optional: screenshot, GIF, or architecture diagram.

## Features
Short bullets of what it can actually do today (not the roadmap).

## Quick start
### Prerequisites
Exact versions of runtimes/tools and external services (DB, queue, etc.).
### Install & run
Copy-pasteable commands, in order, that get to a working state.
### Verify
How to tell it worked (a URL, a command and its expected output).

## Configuration
Table of env vars / config keys: name, purpose, default, required?

## Usage
The most common 1-3 tasks with runnable examples (CLI, API call, code snippet).

## Project structure
Annotated tree of top-level directories only. One line per entry explaining its role.
For layered/hexagonal/monorepo setups, explain how the layers relate.

## Development
Run tests, lint, build, migrations, local services. Contribution basics or a link to CONTRIBUTING.md.

## Deployment (if relevant)
## Documentation / Links
## License
```

## Writing rules

- **Lead with value.** The first screen should answer what, why, and for whom without scrolling past install steps.
- **Commands must be copy-pasteable.** Use fenced code blocks with a language tag, no `$` prompts, one logical step per block, and note the working directory when it matters.
- **Be specific.** "Go 1.22+, MySQL 8" beats "a recent Go and a database". Specific details are what let a reader trust the doc and unstick themselves.
- **Describe the present.** Document what works now. Put plans in a short "Roadmap" or in issues, not in Features.
- **Prefer tables for config and short lists for features;** prose for the overview. Avoid heavy emoji, marketing language, and walls of badges.
- **Keep one source of truth.** If something is already documented in depth elsewhere (API spec, architecture doc), link it rather than duplicating it, since duplicates drift out of date.
- **Match the project's voice and conventions** (existing docs, language, tone). Write in English unless the repo or user clearly uses another language.
- **Security hygiene.** Never put real secrets, tokens, or internal hostnames in the README. Use placeholders like `your-api-key`, and point to `.env.example`.

## Adapting to project type

- **Library/package:** emphasize install, a minimal usage example, and API overview; add supported versions.
- **Service/backend:** emphasize prerequisites, config, how to run locally (incl. DB and migrations), health check endpoint, and architecture overview.
- **CLI tool:** show install, a `--help` summary, and 2-3 realistic example invocations.
- **Frontend/app:** screenshots, dev server command, build/deploy, environment config.
- **Monorepo:** a map of packages/services with one line each and links to each sub-README; shared setup at the root.

## Final check

Before delivering, confirm: title and one-liner are present; Quick start commands are traceable to real files in the repo; every env var listed exists; no placeholder text remains except intentional `TODO:` items, which you should list for the user at the end of your reply.
