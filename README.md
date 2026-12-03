# tokky

**Token-aware context optimizer that distills repository XML snapshots into lean, high-signal LLM prompts.**

`tokky` is a fast, zero-dependency CLI companion designed to sit downstream of [`context-generate`](https://github.com/pchaher03/context-generate). While `context-generate` watches your repository in real time and maintains `.context/live-context.xml`, `tokky` analyzes that XML snapshot, prunes low-signal bloat, enforces strict token budgets, and compiles a ready-to-paste prompt tailored to your exact task.

---

## Why `tokky`?

* **Strict Token Budgets (`--max-tokens`):** Never blow past a model's context window or overpay for bloated prompts. `tokky` ranks files by priority and task relevance to pack maximum signal inside your target token ceiling.
* **Smart Compression Modes:** Keep full source code for focal files while compressing supporting modules down to function/class signatures, exports, and docstrings (`--mode skeleton`) or stripping comments/whitespace noise (`--mode compact`).
* **Task-Aware Prompt Forging:** Automatically wraps the distilled codebase in structured prompt templates (`bugfix`, `review`, `feature`, `audit`) alongside your project's `<configuration>` rules and directory tree.
* **Before/After Token Telemetry:** Prints a clear breakdown of raw XML tokens vs. optimized prompt tokens, percentage saved, and which files were kept, skeletonized, or dropped.
* **Unix Pipe & Clipboard Ready:** Reads `.context/live-context.xml` by default, accepts `stdin` pipes, and outputs clean Markdown/XML to `stdout`, a file, or directly to your system clipboard.
* **Cross-Platform Single Binary:** Distributed as a standalone native executable for **Linux**, **macOS**, and **Windows**—no runtime required.

---

## Quick Start

### Installation

Download the latest binary for your OS from the [Releases](https://github.com/pchaher03/tokky/releases) page and add it to your `PATH`.

```bash
# Verify installation
tokky --version
```

### Usage

```bash
# Optimize .context/live-context.xml under a 16k token budget and print to stdout
tokky --max-tokens 16000

# Focus on specific files/keywords for a bugfix and copy straight to clipboard
tokky --task bugfix --focus "internal/watcher,debounce" --max-tokens 12000 --copy

# Compress non-focal files to structural signatures only
tokky --mode skeleton --max-tokens 8000 -o .context/prompt.md

# Preview token savings without generating the full prompt
tokky stats .context/live-context.xml

# Pipe directly from stdin
cat .context/live-context.xml | tokky --max-tokens 10000
```

---

## How It Fits With `context-generate`

```text
[ Your Codebase ] ──(fsnotify)──▶ context-generate ──▶ .context/live-context.xml
                                                                │
[ LLM Chat / API ] ◀──(lean prompt)── tokky ◀───────────────────┘
```

1. `context-generate` handles live file watching, `.gitignore` / `.contextignore` filtering, and differential SHA-256 XML snapshots.
2. `tokky` reads `.context/live-context.xml` and performs token-budget optimization, relevance ranking, signature extraction, and prompt framing.

---

## License

MIT