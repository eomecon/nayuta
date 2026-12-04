# 那由它 · nayuta

**Agent Orchestration & Workflow Runtime**

> 不实现 agent，只做 agent 的调用与编排。

[中文](README.md) · [English](README.en.md)

**状态：2026-12-04 立项 · 方案阶段 · 尚无可用代码**

> **项目说明**：本项目由 Agent 开发工具自主推导与实现——从立项、架构、文档到代码，均由 agent 在人的目标设定与评审下推进。

---

## 这是什么

那由它（nayuta）是一个 **agent 编排与工作流运行时**。

它不训练模型，不实现 agent 的推理循环，也不自研 planner。它把市场上已有的 agent——Claude Code、Codex CLI、Gemini CLI、HTTP/OpenAI 兼容服务、ACP/A2A 端点等——统一接入为可调用单元，然后负责：

- 什么时候触发
- 谁来判断做不做
- 授权给谁、做什么
- 如何执行、失败怎么办
- 结果交给谁、如何回复
- 全过程如何留痕、复现、审计

一句话：**用工作流承载确定性流程，用工单承载开放式工作，把市场上的 agent 组织起来。**

## 为什么需要它

单个 agent 已经能完成很多任务，但把多个 agent 长期组织起来仍然很难：

- 调用一次容易，**可监督、可恢复、可审计**很难
- 流程写死容易，**开放式工作**很难
- 接一个 agent 容易，**换 agent、组合 agent** 很难
- 跑通一次容易，**失败重试、人工介入、成本控制**很难

nayuta 想补的是这一层：不是更强的 agent，而是 agent 之间的 **流水线、工单与账本**。

## 核心模型

### Router / Worker

| 角色 | 职责 | 不做什么 |
|---|---|---|
| **Router** | 长驻调度主体：收事件、判断、授权、派工、收报告、找人、回复 | 不执行具体任务 |
| **Worker** | 每个工单一个执行主体：独立 Session、独立目录、独立工具集 | 不感知全局路由 |

两者只通过 `Assignment / Report / Input` 契约通信，因此任意一方都可以被替换。

### 双泳道

| | Workflow（工作流） | Ticket（工单） |
|---|---|---|
| 回答的问题 | “怎么干” | “要干什么” |
| 形态 | 可版本化的 YAML DAG | 被授权的工作单元 |
| 适合 | 确定性、可复现的流程 | 开放式、无法预先规定的工作 |
| 状态机 | 节点级重试 / 恢复 | Report / Attention 生命周期 |

两条泳道不是两个产品，而是同一个 superagent 的两种工作方式：

- **Workflow 是计划，Ticket 是授权。**
- **Assignment 是唯一的数据接口**：可以只带任务说明，也可以引用一个 `workflow_version`。
- **Run 统一记录，但不混状态机**：工作流 run 有节点级状态，工单 assignment 有 Report / Attention 生命周期。

```
工作流泳道   Trigger → Policy → Workflow Run → Node DAG → Run / StepRun
                    ▲                                    │
                    │ ② Assignment 引用 workflow_version   │ ① ticket 节点
                    │                                    ▼
工单泳道     Source → Trigger/Thread → Eval → Ticket → Assignment → Dispatch → Worker
             → Report → Attention / Input / Channel

共享底座：Adapter Registry · Worker Pool · Run Ledger · Policy/Mandate
          Artifacts · Secrets · Desktop / CLI / Serve
```

### 一个工作流示例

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
      汇总 {{ input.date }} 的笔记变更，输出 Markdown 摘要。

  - id: review
    type: approval
    depends_on: [collect]
    message: "确认摘要后发布？"

  - id: publish
    agent: codex
    depends_on: [review]
    prompt: |
      将以下摘要发布到团队日志：
      {{ steps.collect.output }}
```

## 不是什么

- 不是单体超级 agent，不以模型能力为核心
- 不是多 agent 自由聊天室，工作走工单与 Assignment
- 不是纯工作流自动化工具，工作流只是两条泳道之一
- v1 不自研推理与 planner
- v1 不做公开 agent 市场平台，先做接入协议与本地注册表
- v1 不做多租户 SaaS 与移动端

## 技术栈

| 层 | 选型 |
|---|---|
| 语言 | **XGo** |
| CLI | **goplus/cobra** |
| 桌面 | **egoist/mygo**（纯 Go、无 cgo，原生 UI 渲染，无 Web 代码） |
| 数据库 | **SurrealDB**（本地优先，图与文档能力） |
| 交付形态 | 桌面应用 + CLI，可选 `nayuta serve` |

## 当前状态

- **2026-12-04**：项目立项，定位、边界、技术底座与 M0 前全部决策已落定
- **2026-12-05**：M0（MVP）开发完成并打包——`nayuta-0.1.0-arm64.dmg`（macOS arm64）
- MVP 能力：三栏框架与多标签、agent 检测与一键安装（claude / codex / hermes，官方安装命令）、内置终端（Ghostty 仿真）、文本 / Markdown 查看、托盘与单实例
- 已完成：
  - [立项书 v0.12](docs/立项书.md)：定位、双泳道、核心抽象、UI 布局、数据模型、MVP 定义、决策记录
  - [功能清单 v0.1](docs/功能清单.md)：166 条功能候选，未排期，不代表 v1 承诺
  - [M0 任务拆解](docs/M0-任务拆解.md)：21 任务 / 5 批次的执行结果与勘误记录
  - [M1 任务拆解](docs/M1-任务拆解.md)：项目与文档（三栏工作台），待开工
- 下一步：MVP 人工验收后发布 v0.1.0，进入 M1 项目与文档；引擎与 adapter 延后为 M1.1

## 路线图

| 阶段 | 目标 | 关键交付 |
|---|---|---|
| **M0** MVP | 10 分钟完成检测→安装→终端跑通 agent | 三栏框架、设置页与 agent 安装（官方安装命令）、内置终端（只读流式）、文本/MD 阅读器、托盘、v0.1 包 |
| **M1** 项目与文档 | 三栏工作台 | 项目加入/切换、内容区（tab 管理参考 Orca：多标签/分栏/重排）、右侧文档列表、md 渲染、语法高亮 |
| **M1.1** 引擎与 adapter（延后） | 跑通一次外部 agent 调用 | ADR、schema v0、CLI 骨架、Adapter、Dispatch 状态机、交互式终端 |
| **M2** 工作流与静态路由 | 确定性的 DAG 执行 | YAML、DAG 调度、静态路由、typed mailbox、断点恢复 |
| **M3** DSH 泳道 | 开放式工单闭环 | Source / Trigger、Eval / Decision / Mandate、Ticket / Assignment / Report、Attention |
| **M4** 多 agent 与审批 | 可用产品雏形 | HTTP adapter、warm pool、审批、cron / webhook |
| **M5** 硬化与发布 | v1.0 | 密钥保险箱、备份恢复、契约测试、安全 review、签名打包 |

## 文档

| 文档 | 内容 |
|---|---|
| [立项书](docs/立项书.md) | 项目定位、Superagent 定义、双泳道、核心抽象、架构、数据模型、里程碑、验收标准 |
| [功能清单](docs/功能清单.md) | 运行时、自动化、工作台、Bots、Rooms、记忆、治理、生态、渠道、非功能需求与开放问题 |

## 仓库结构（规划）

```
nayuta/
├── cmd/            # CLI（goplus/cobra）
├── app/            # 桌面应用（mygo）
├── internal/
│   ├── engine/     # DAG、调度、状态机
│   ├── router/     # Router、static / pinned / dsh 路由
│   ├── worker/     # Worker Pool、槽位、warm session
│   ├── source/     # GitHub、Feishu、webhook、cron
│   ├── ticket/     # Eval、Decision、Mandate、工单生命周期
│   ├── policy/     # Gate、Assessment、Policy 版本
│   ├── adapters/   # CLI、HTTP、ACP
│   ├── registry/   # Manifest、注册表
│   ├── workspace/  # 工作区与 worktree
│   ├── artifacts/  # 产物
│   ├── secrets/    # 密钥保险箱
│   ├── store/      # SurrealDB repositories
│   └── api/        # 本地 API
├── web/            # WebView 前端
├── workflows/      # 示例与内置流程
├── migrations/
└── docs/adr/
```

## 参与

项目目前处于**方案评审阶段**，欢迎通过 Issue 讨论定位、边界与实现取舍。

在进入编码前，优先确认：

1. 首批接入的 agent 与 Source
2. Router 模式与 Worker 池形态
3. Policy 保真度与审批边界
4. 桌面端 UI 形态与 IPC 边界

原则：**先定契约，再写实现；先跑通闭环，再扩能力。**

## 参考

- [deepseek-ai/dsh-superagent-prototype](https://github.com/deepseek-ai/dsh-superagent-prototype)：Router / Worker 语义来源（研究原型）
- [egoist/mygo](https://github.com/egoist/mygo)：Go 桌面应用框架
- [goplus/cobra](https://github.com/goplus/cobra)：spf13/cobra 的 XGo 分支
- [SurrealDB](https://surrealdb.com/)：多模型数据库
- Orca：本机编排器的 Dispatch 状态机、decision gate、typed mailbox、worktree 设计参考
- [multica-ai/multica](https://github.com/multica-ai/multica)：Go server + daemon + provider adapter 矩阵参考

## License

TBD。首个可发布版本前确定。

---

**那由它（nayuta）**，取“极大之数”之意，指向可接入的 agent、工作流与工单数量。

2026-12-04 立项。
