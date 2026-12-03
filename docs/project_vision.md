# Project Vision: `tokky`

## 1. Problem Statement
Live repository context generators (like `context-generate`) solve the problem of keeping an LLM synchronized with local code changes, but large codebases quickly produce XML snapshots exceeding 50,000–200,000+ tokens. Sending an entire repository snapshot on every prompt is expensive, introduces "lost-in-the-middle" attention degradation, and wastes context budget on untouched boilerplate.

## 2. Core Vision
Act as a fast, deterministic **"prompt-making machine"** that sits between raw repository context snapshots and the LLM. `tokky` ingests structured `<project_context>` XML files, analyzes per-file token costs and structural relevance, compresses or prunes low-priority files, and outputs an optimized, task-framed prompt that fits cleanly within any user-defined token ceiling.

## 3. Key Differentiators
* **Decoupled Pipeline Architecture:** Unlike monolithic context tools that mix file-system watching with heavy AST/token heuristics, `tokky` operates purely on structured XML snapshots—keeping `context-generate` lightweight while letting `tokky` evolve rapidly as an independent optimizer.
* **Multi-Tier Compression (Full → Skeleton → Tree-Only):** Instead of binary "include or drop" truncation, `tokky` degrades gracefully—keeping full code for focal files, extracting structural signatures for supporting files, and preserving dropped paths in `<directory_tree>` so the LLM still knows the full repo layout.
* **Deterministic, Explainable Token Accounting:** Every run reports exact token budgets, compression ratios, and per-file inclusion decisions rather than opaque black-box truncation.
* **Local-First & Zero Network Overhead:** Performs all XML parsing, symbol extraction, and token budgeting offline in milliseconds with zero API calls or external runtimes.

---

## 4. Functional Requirements (FR)

### 4.1 Input Ingestion & CLI Interface
* **FR-01 (Default & Explicit Input):** Running `tokky` with no file argument must default to reading `.context/live-context.xml` in the current directory; `tokky [path]` must accept any custom XML snapshot path or `-` for `stdin` piping.
* **FR-02 (CDATA-Safe Streaming XML Parser):** Must parse `<project_context>`, `<configuration>`, `<directory_tree>`, and `<file path="..." language="..." tokens="...">` elements, properly unescaping split CDATA sequences (`]]]]><![CDATA[>`)[cite: 2, 3].
* **FR-03 (Output Routing):** Must support writing the optimized prompt to `stdout` (default), a target file (`-o` / `--output`), or the OS clipboard (`--copy` / `-c`).

### 4.2 Token Analysis & Telemetry
* **FR-04 (Snapshot Audit Command):** Providing `tokky stats [path]` must display total tokens, file count, top token-heavy files, and language token distribution without emitting a full prompt.
* **FR-05 (Optimization Report):** Every optimization run must print a concise stderr telemetry summary (`raw_tokens -> optimized_tokens`, `% saved`, `full_files`, `skeleton_files`, `dropped_files`) so `stdout` remains clean for piping.

### 4.3 Ranking & Token Budget Enforcement
* **FR-06 (Hard Token Ceiling):** When `--max-tokens <N>` is specified, the output prompt must not exceed `N` tokens (accounting for prompt wrapper overhead, configuration, and directory tree).
* **FR-07 (Relevance Scoring & Focus Pinning):** Must score and rank files using:
  1. Explicit `--focus` path/glob/keyword matches (highest priority).
  2. Files ordered at the top of `<files>` (honoring `priority_files` from `context-generate`)[cite: 6].
  3. Dependency/import proximity and compact signal density.
* **FR-08 (Topology Preservation):** Even when files are dropped due to `--max-tokens`, the full `<directory_tree>` must remain intact by default so the LLM retains global architectural awareness.

### 4.4 Compression & Prompt Forging
* **FR-09 (Compression Modes):** Must support selectable compression strategies via `--mode`:
  * `full`: Include complete source blocks up to `--max-tokens`.
  * `compact`: Strip block/line comments (preserving docstrings/directives) and collapse redundant blank lines.
  * `skeleton`: Keep full code for focal files and extract only package/module headers, type/struct/class definitions, and function/method signatures for supporting files.
  * `auto`: Automatically escalate from `full` → `compact` → `skeleton` on lower-ranked files until the `--max-tokens` budget is satisfied.
* **FR-10 (Task Prompt Templates):** Must support `--task <preset>` (`raw`, `bugfix`, `review`, `feature`, `refactor`) and `--prompt "<user instruction>"` to wrap the compressed context in clear, role-specific LLM instructions.
* **FR-11 (Project Policy File):** Must support an optional `.tokky.yaml` config file for default token budgets, custom prompt templates, and permanent focus/exclude rules.

---

## 5. Non-Functional Requirements (NFR)

### 5.1 Performance & Efficiency
* **NFR-01 (Optimization Latency):** Parsing, scoring, compressing, and rendering a 5,000-file (`~500k` token) XML snapshot must complete in **< 100ms**.
* **NFR-02 (Memory Efficiency):** Peak RAM usage must stay **< 50 MB** on standard repository snapshots (`< 10 MB` XML files).

### 5.2 Portability & Distribution
* **NFR-03 (Zero Runtime Dependencies):** Must compile to a single, statically linked native binary (`CGO_ENABLED=0`) with zero external runtimes.
* **NFR-04 (Cross-Platform Parity):** Must build and pass automated tests on **Linux**, **macOS**, and **Windows** (`amd64` and `arm64`).
* **NFR-05 (Clean Pipe Discipline):** Diagnostic logs and token savings reports must strictly write to `stderr` so `tokky | pbcopy` or `tokky > prompt.md` never corrupts the generated prompt.

### 5.3 Reliability & Privacy
* **NFR-06 (Malformed Input Resilience):** Missing files, empty XML snapshots, or unknown file extensions must fall back gracefully with actionable error messages rather than panicking.
* **NFR-07 (100% Offline Execution):** Must make zero outbound network connections.

---

## 6. Locked Tech Stack & Architectural Constraints
* **Language:** **Go (1.23+)** — Matches `context-generate` for shared domain idioms, single-binary distribution, fast streaming `encoding/xml`, and zero-CGo cross-compilation[cite: 6].
* **CLI Framework:** `github.com/spf13/cobra` — Consistent flag ergonomics (`--max-tokens`, `--mode`, `--task`, `--focus`, `stats`)[cite: 6].
* **XML Parsing:** Go standard library `encoding/xml` (streaming token decoder for low memory overhead).
* **Signature Extraction:** Pure-Go language-aware structural extractors (Go, Python, TypeScript/JavaScript, Rust, Java/C-family) with generic indentation/brace fallback so `CGO_ENABLED=0` cross-compilation stays fast and reliable.
* **Config Parser:** `gopkg.in/yaml.v3` — Parses optional `.tokky.yaml` profiles[cite: 6].
* **Release Pipeline:** **GoReleaser** via GitHub Actions[cite: 6].

---

## 7. Implementation Roadmap

### `v0.1.0` — Core XML Ingestion, Stats & Budget Truncation (MVP)
* CLI scaffold (`tokky`, `tokky stats`, `--version`, `--help`) with `stdin` and file input support.
* Streaming `encoding/xml` parser with split-CDATA reconstruction.
* `tokky stats` analyzer (per-file token breakdown, language stats, largest files).
* Priority-aware `--max-tokens` budget packer (`full` mode) with `stderr` savings telemetry and `-o` file output.

### `v0.2.0` — Smart Compression (`compact` & `skeleton` Modes)
* Comment and whitespace compaction engine (`--mode compact`).
* Pure-Go structural signature extractors (`--mode skeleton`) for Go, Python, TypeScript/JavaScript, and brace-delimited languages.
* Adaptive `--mode auto` waterfall (full focal files + skeleton supporting files).

### `v0.3.0` — Prompt Forging Engine, Focus Scoring & Clipboard
* `--focus` keyword/glob relevance scoring and import-graph proximity boosting.
* `--task` prompt templates (`bugfix`, `review`, `feature`, `refactor`) and `--prompt` user query injection.
* Native cross-platform clipboard support (`--copy`) and `.tokky.yaml` preset profiles.

### `v0.4.0` — Accurate Tokenizer Profiles & Diff-Aware Context
* Model-specific tokenizers (cl100k / o200k / Gemini BPE approximations) via `--model`.
* Optional `git diff` awareness (`--git-diff`) to automatically boost recently modified files as focal targets.