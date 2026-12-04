# nayuta

**Agent Orchestration & Workflow Runtime**

> We don't build agents. We build the runtime that organizes them.

[中文](README.md) · [English](README.en.md)

**Status: chartered on 2026-12-04 · design stage · no usable code yet**

> **Project note**: This project is autonomously derived and built with agent development tools—from charter and architecture to documentation and code, it is driven by agents under human goal-setting and review.

---

## What it is

nayuta is an **agent orchestration and workflow runtime**.

It does not train models, implement an agent's reasoning loop, or build its own planner. It connects existing agents—Claude Code, Codex CLI, Gemini CLI, OpenAI-compatible HTTP services, ACP/A2A endpoints—into a single callable surface, and takes care of:

- when work is triggered
- who decides whether to do it
- what is authorized, and for whom
- how it runs, and what happens on failure
- where the result goes, and how to reply
- how the whole process is recorded, reproduced, and audited

In one sentence: **workflows carry deterministic processes, tickets carry open-ended work, and nayuta organizes the agents on the market.**

## Why

A single agent can already do a lot. Organizing multiple agents over time is still hard:

- one-off calls are easy; **supervision, recovery, and auditability** are hard
- hard-coded pipelines are easy; **open-ended work** is hard
- integrating one agent is easy; **swapping and composing agents** is hard
- a successful run is easy; **retries, human handoff, and cost control** are hard

nayuta fills that layer: not a stronger agent, but the **pipeline, ticket, and ledger between agents**.

## Core model

### Router / Worker

| Role | Responsibility | Does not |
|---|---|---|
| **Router** | Long-lived orchestrator: receive events, decide, authorize, dispatch, collect reports, ask humans, reply | Execute the work itself |
| **Worker** | One executor per ticket: its own session, directory, and tool preset | Know about global routing |

The two communicate only through the `Assignment / Report / Input` contract, so either side can be replaced.

### Dual lanes

| | Workflow | Ticket |
|---|---|---|
| Question | "How to do it" | "What is authorized" |
| Form | Versioned YAML DAG | Authorized unit of work |
| Good for | Deterministic, reproducible processes | Open-ended work that cannot be fully specified upfront |
| State machine | Node-level retry / recovery | Report / Attention lifecycle |

They are not two products. They are two ways of working for the same superagent:

- **A workflow is a plan; a ticket is an authorization.**
- **Assignment is the only data interface**: it may carry a task description, or reference a `workflow_version`.
- **Runs share a ledger but not a state machine**: workflow runs have node-level state; ticket assignments have a Report / Attention lifecycle.

```
Workflow lane   Trigger → Policy → Workflow Run → Node DAG → Run / StepRun
                    ▲                                    │
                    │ ② Assignment references             │ ① ticket node
                    │   workflow_version                  ▼
Ticket lane     Source → Trigger/Thread → Eval → Ticket → Assignment → Dispatch → Worker
                → Report → Attention / Input / Channel

Shared base: Adapter Registry · Worker Pool · Run Ledger · Policy/Mandate
             Artifacts · Secrets · Desktop / CLI / Serve
```

### A workflow example

```yaml
name: daily-digest
version: 1
trigger:
  cron: "0 8 * * *"
steps:
  - id: collect
    agent: claude-code
    workspace: ~/notes
    prompt: |
      Summarize note changes for {{ input.date }} as Markdown.

  - id: review
    type: approval
    depends_on: [collect]
    message: "Publish this summary?"

  - id: publish
    agent: codex
    depends_on: [review]
    prompt: |
      Publish the following summary to the team log:
      {{ steps.collect.output }}
```

## What it is not

- Not a monolithic super-agent built around model capability
- Not a multi-agent free-form chat room; work goes through tickets and assignments
- Not a pure workflow automation tool; workflows are only one of two lanes
- v1 does not build its own reasoning loop or planner
- v1 does not build a public agent marketplace; it starts with an integration contract and a local registry
- v1 does not target multi-tenant SaaS or mobile

## Stack

| Layer | Choice |
|---|---|
| Language | **XGo** |
| CLI | **goplus/cobra** |
| Desktop | **egoist/mygo** (pure Go, no cgo, native UI rendering, no web code) |
| Database | **SurrealDB** (local-first, graph + document) |
| Delivery | Desktop app + CLI, optional `nayuta serve` |

## Status

- **2026-12-04**: chartered; positioning, boundaries, stack, and all pre-M0 decisions settled
- **2026-12-05**: M0 (MVP) built and packaged — `nayuta-0.1.0-arm64.dmg` (macOS arm64)
- MVP scope: three-pane shell with tabs, agent detection & one-click install (claude / codex / hermes, official installers), embedded terminal (Ghostty emulation), text / markdown viewing, tray & single instance
- Completed:
  - [Project charter v0.12](docs/立项书.md) (Chinese): positioning, dual lanes, core abstractions, UI layout, data model, MVP definition, decision log
  - [Feature backlog v0.1](docs/功能清单.md) (Chinese): 166 candidate features, unscheduled, not a v1 commitment
  - [M0 task breakdown](docs/M0-任务拆解.md) (Chinese): 21 tasks / 5 batches with results and corrections
  - [M1 task breakdown](docs/M1-任务拆解.md) (Chinese): projects & documents workbench, pending start
- Next: accept the MVP, release v0.1.0, then M1 projects & documents; the engine & adapter move to M1.1

## Roadmap

| Phase | Goal | Key deliverables |
|---|---|---|
| **M0** MVP | Detection → install → run an agent in the terminal within 10 minutes | Three-pane shell, settings page with agent install (official installers), embedded terminal (read-only streaming), text/markdown reader, tray, v0.1 package |
| **M1** Projects & documents | Three-pane workbench | Project add/switch, content area (Orca-style tabs: multi-tab, split, reorder), document list on the right, markdown rendering, syntax highlighting |
| **M1.1** Engine & adapter (deferred) | One external agent call end to end | ADRs, schema v0, CLI skeleton, adapter, dispatch state machine, interactive terminal |
| **M2** Workflows & static routing | Deterministic DAG execution | YAML, DAG scheduler, static router, typed mailbox, checkpoint recovery |
| **M3** DSH lane | Open-ended ticket loop | Source / Trigger, Eval / Decision / Mandate, Ticket / Assignment / Report, Attention |
| **M4** Multi-agent & approvals | Usable product shape | HTTP adapter, warm pool, approvals, cron / webhook |
| **M5** Hardening & release | v1.0 | Secrets vault, backup/restore, contract tests, security review, signed packages |

## Documentation

| Document | Contents |
|---|---|
| [Project charter](docs/立项书.md) | Positioning, superagent definition, dual lanes, core abstractions, architecture, data model, milestones, acceptance criteria (Chinese) |
| [Feature backlog](docs/功能清单.md) | Runtime, automation, workbench, bots, rooms, memory, governance, ecosystem, channels, non-functional requirements, open questions (Chinese) |

## Repository layout (planned)

```
nayuta/
├── cmd/            # CLI (goplus/cobra)
├── app/            # Desktop app (mygo)
├── internal/
│   ├── engine/     # DAG, scheduler, state machines
│   ├── router/     # Router; static / pinned / dsh routing
│   ├── worker/     # Worker pool, slots, warm sessions
│   ├── source/     # GitHub, Feishu, webhook, cron
│   ├── ticket/     # Eval, Decision, Mandate, ticket lifecycle
│   ├── policy/     # Gate, Assessment, policy versions
│   ├── adapters/   # CLI, HTTP, ACP
│   ├── registry/   # Manifests and registry
│   ├── workspace/  # Workspaces and worktrees
│   ├── artifacts/  # Artifacts
│   ├── secrets/    # Secrets vault
│   ├── store/      # SurrealDB repositories
│   └── api/        # Local API
├── web/            # WebView frontend
├── workflows/      # Examples and built-in workflows
├── migrations/
└── docs/adr/
```

## Contributing

The project is in **design review**. Issues are welcome on positioning, boundaries, and implementation trade-offs.

Before coding, we want to settle:

1. the first agents and sources
2. router mode and worker pool shape
3. policy fidelity and approval boundaries
4. desktop UI shape and IPC boundary

Principle: **contracts before implementation; close the loop before expanding.**

## References

- [deepseek-ai/dsh-superagent-prototype](https://github.com/deepseek-ai/dsh-superagent-prototype): source of the Router / Worker semantics (research prototype)
- [egoist/mygo](https://github.com/egoist/mygo): Go desktop app framework
- [goplus/cobra](https://github.com/goplus/cobra): XGo fork of spf13/cobra
- [SurrealDB](https://surrealdb.com/): multi-model database
- Orca: reference for the dispatch state machine, decision gates, typed mailboxes, and worktrees
- [multica-ai/multica](https://github.com/multica-ai/multica): reference for the Go server + daemon + provider adapter matrix

## License

TBD, to be decided before the first release.

---

**nayuta** (那由它) is a Chinese name meaning "a number of great magnitude"—a nod to the number of agents, workflows, and tickets it is meant to organize.

Chartered on 2026-12-04.
