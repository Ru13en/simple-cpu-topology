# 🧠 CPU Topology Reader (Architecture-Agnostic)

This project is an experimental system-level tool written in Go that attempts to **read, normalize, and model CPU topology in an architecture-agnostic way** across:

* x86 (Intel / AMD)
* ARM64 (e.g., Apple Silicon, AWS Graviton, mobile-class SoCs)
* Hybrid architectures (P-core / E-core systems)

The goal is to build a **unified logical representation of CPU topology** that can be used for:

* scheduling experiments
* performance modeling
* NUMA-aware systems design
* OS-level research
* workload placement simulation

---

# ⚙️ What it does

The program reads system CPU topology from:

* `/sys/devices/system/cpu/` (Linux sysfs)
* `/proc/cpuinfo`

and builds a **partially hierarchical topology model with orthogonal domains**:

```
System
├── NUMA Node(s)        (memory locality domains)
├── Package(s)          (physical sockets / SoC)
│     └── Compute Domain
│           └── Core
│                └── Thread (CPU)
```

---

# 🧠 Key Design Idea

Unlike traditional tools (e.g. `lscpu`), this project:

✔ normalizes different CPU architectures into a single model
✔ attempts to unify:

* Intel hybrid topology (P/E cores)
* AMD chiplet design
* ARM DSU / cluster-based designs

✔ uses fallback heuristics when hardware metadata is missing

✔ separates memory locality (NUMA) from compute hierarchy (package/core/thread),
avoiding incorrect assumptions in strictly hierarchical models

---

# 🔍 Architecture Awareness

The system explicitly handles:

### Intel / AMD (x86)

* package ID
* core ID
* logical CPU grouping
* hybrid core detection (P-core vs E-core)

### ARM64

* DSU / cluster grouping (`cluster_id`)
* LLC-based fallback grouping
* SoC-style package mapping

---

# 🧪 Testing Strategy

The project uses **two-layer testing**:

## 1. Unit Tests (Mocked CPU Topology)

File: `main_test.go`

* deterministic
* CI-safe
* no dependency on hardware
* validates:

  * topology building
  * classification logic
  * NUMA grouping
  * regression behavior

Run:

```bash
go test ./... -v
```

---

## 2. E2E Tests (Real CPU Topology)

File: `e2e_test.go`

* runs on actual machine CPU
* uses `SystemCPUReader`
* architecture-dependent (x86 + ARM runners in CI)

Validated properties:

* system CPU is readable
* topology builds without crashing
* invariants hold (no strict structural assumptions)

Run:

```bash
go test -v -tags=e2e
```

---

# 🚀 CI Pipeline

GitHub Actions runs:

## 🧪 Unit Tests

* stable
* runs on x86 GitHub runner
* validates core logic

## ⚙️ E2E Tests (Multi-Arch Matrix)

Runs on:

| Runner           | Architecture |
| ---------------- | ------------ |
| ubuntu-latest    | x86_64       |
| ubuntu-24.04-arm | ARM64        |

This ensures:

* Intel/AMD topology compatibility
* ARM DSU cluster detection behavior
* cross-architecture consistency

---

# 📊 Example Output

```
CPUs detected: 8

=== TOPOLOGY ===
[system 0] CPUs=[] class= cost=0.00
  [numa 0] ...
  [package 0] ...
    [compute 0] ...
      [core 0] CPUs=[0] class=p-core cost=1.00
```

Note: NUMA and Package are independent domains; CPUs are associated with both.

---

# 🧩 Core Concepts

### CPUInfo

Represents a single logical CPU with:

* package ID
* core ID
* cluster ID (ARM)
* NUMA node ID (from sysfs when available)
* vendor/model metadata

---

### Domain Model

A tree-based structure for compute hierarchy, with additional orthogonal domains:

```go
System
├── NUMA Domains (CPU grouping by memory locality)
└── Package Domains
      └── Compute → Core → Thread
```

---

### 🧠 Topology Model Notes

```
Each CPU belongs to multiple domains simultaneously:

- exactly one NUMA node (memory locality)
- exactly one package (physical socket / SoC)

These domains are modeled independently and are not strictly hierarchical.
```

---

### Core Classification

Heuristics classify cores into:

* `p-core` → performance cores
* `e-core` → efficiency cores
* `arm-core` → ARM CPU cores
* `unknown`

---

# ⚠️ Limitations

This project is experimental and subject to hardware variance:

* `cluster_id` may not exist on all systems
* Linux virtualized environments may hide topology details
* NUMA grouping is derived from Linux sysfs (`/sys/devices/system/cpu/cpuX/nodeY`) when available
* Falls back to a single-node assumption if NUMA data is not exposed (common in VMs)
* real-world CPU topology is not always fully exposed

---

# 🛠 Requirements

* Go 1.22+
* Linux (for full sysfs support)
* GitHub Actions (optional CI)

---

# 🚀 Running locally

```bash
go run main.go
```

Run tests:

```bash
go test ./... -v
```

Run E2E tests:

```bash
go test -v -tags=e2e
```
