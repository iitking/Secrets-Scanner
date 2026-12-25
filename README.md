<div align="center">

# 🔐 Secrets Scanner

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![HIBP](https://img.shields.io/badge/HIBP-Integrated-2A6DB2?style=for-the-badge)](https://haveibeenpwned.com/API/v3)
[![SARIF](https://img.shields.io/badge/SARIF-v2.1.0-orange?style=for-the-badge)](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html)
[![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-Ready-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](https://github.com/features/actions)
[![License: AGPLv3](https://img.shields.io/badge/License-AGPL_v3-purple?style=for-the-badge)](https://www.gnu.org/licenses/agpl-3.0)

**Production-grade secrets scanner for codebases and git repositories — 150 detection rules, Shannon entropy analysis, HIBP breach verification, SARIF output, and Git pre-commit hook integration. Written in Go.**

</div>

---

## 🚀 Why This Project Stands Out

> `git-secrets`, `truffleHog`, and `detect-secrets` are either brittle regex tools or slow Python scripts. Portia is a **fast, concurrent, production-hardened Go binary** with a 5-layer false positive defense system, breach database integration, and GitHub Actions SARIF support out of the box.

- **5-layer false positive defense** — keyword pre-filter → structural validation → stopwords → allowlists → entropy
- **HIBP k-anonymity** — your secrets are never sent anywhere; only a 5-char SHA1 prefix leaves your machine
- **SARIF v2.1.0 output** — results appear directly in GitHub Security tab with zero extra config
- **Pre-commit hook integration** — `portia install-hook` blocks secret commits before they ever reach your repo

---

## ⚙️ What It Does

| Feature | Detail |
|---|---|
| 📋 **150 Detection Rules** | AWS, GitHub, GitLab, GCP, Azure, Slack, Stripe, Twilio, SendGrid, SSH/PGP, JWT, passwords, connection strings, 100+ more |
| 🔢 **Shannon Entropy Analysis** | Detects high-randomness strings that look like secrets even without a known pattern |
| 🔑 **HIBP Breach Verification** | k-anonymity protocol — checks if your secret appears in known data breaches |
| 📁 **Directory + Git History Scan** | Full git history scanning with branch, depth, and date-range filters |
| 🪝 **Git Pre-commit Hook** | `portia install-hook` — blocks commits containing secrets automatically |
| 📊 **Multiple Output Formats** | Colored terminal, JSON, SARIF v2.1.0 for GitHub Security tab |
| ⚡ **Concurrent Pipeline** | Bounded worker pools — scans large repos without saturating CPU |
| ⚙️ **Flexible Config** | TOML via `.portia.toml` or `pyproject.toml [tool.portia]` |

---

## 🏗️ Architecture

```mermaid
flowchart TD
    SRC["📂 Source\nDirectory Scanner\nor Git History Walker"]
    CHUNK["✂️ Chunker\nConcurrent bounded\nworker pools"]
    KW["🔑 Keyword Pre-filter\nFast string match\nbefore regex"]
    REG["📋 Regex Engine\n150 built-in rules\nAWS · GH · GCP · Azure\nStripe · JWT · SSH ..."]
    ENT["🎲 Shannon Entropy\nHigh-randomness\nstring detection"]
    FP["🛡️ False Positive Defense\nStructural validation\nStopwords · Allowlists"]
    HIBP["🔒 HIBP Breach Check\nk-anonymity protocol\n5-char SHA1 prefix only\nopt-in via --hibp"]
    REP["📊 Reporter"]
    T["🖥️ Terminal\nColored output\nSeverity sorted"]
    J["📄 JSON\nMachine readable\nmasked secrets"]
    S["🔐 SARIF v2.1.0\nGitHub Security tab\ndirect upload"]

    SRC --> CHUNK --> KW --> REG --> ENT --> FP --> HIBP --> REP
    REP --> T
    REP --> J
    REP --> S
```

---

## 📦 Install

```bash
# One-line install
curl -fsSL https://raw.githubusercontent.com/CarterPerez-dev/portia/main/install.sh | bash

# Or via Go
go install github.com/CarterPerez-dev/portia/cmd/portia@latest
```

---

## 🚦 Quick Start

```bash
# Scan current directory
portia scan .

# Scan full git history
portia git .

# Scan only staged changes (pre-commit)
portia git --staged .

# Install git pre-commit hook (blocks secret commits)
portia install-hook

# Output as SARIF for GitHub Security tab
portia scan . --format sarif > results.sarif

# Check secrets against HIBP breach database
portia scan . --hibp
```

> [!TIP]
> Uses [`just`](https://github.com/casey/just) as a command runner — type `just` to see all commands.
> Install: `curl -sSf https://just.systems/install.sh | bash -s -- --to ~/.local/bin`

---

## 📋 Commands Reference

| Command | Description |
|---|---|
| `portia scan [path]` | Scan a directory for secrets |
| `portia git [repo]` | Scan git history for secrets |
| `portia install-hook [repo]` | Install git pre-commit hook |
| `portia uninstall-hook [repo]` | Remove portia pre-commit hook |
| `portia init` | Initialize `.portia.toml` config |
| `portia pyproject` | Create `pyproject.toml` with `[tool.portia]` |
| `portia config rules` | List all 150 detection rules |
| `portia config show` | Show active configuration |

**Global flags:** `--format` (terminal/json/sarif) · `--verbose` · `--no-color` · `--exclude` · `--max-size` · `--hibp` · `--config`

**Git flags:** `--branch` · `--since` · `--depth` · `--staged`

---

## 🔄 CI/CD Integration

GitHub Actions workflow included — SARIF results upload directly to your repo's **Security tab**:

```yaml
# .github/workflows/secrets-scan.yml  (already included)
- name: Scan for secrets
  run: ./portia scan . --format sarif > results.sarif

- name: Upload to GitHub Security
  uses: github/codeql-action/upload-sarif@v3
  with:
    sarif_file: results.sarif
```

---

## 📚 Learn Modules

| Module | Topic |
|---|---|
| [00 - Overview](learn/00-OVERVIEW.md) | Prerequisites and quick start |
| [01 - Concepts](learn/01-CONCEPTS.md) | Secret sprawl, entropy, and breach databases |
| [02 - Architecture](learn/02-ARCHITECTURE.md) | System design and concurrent pipeline |
| [03 - Implementation](learn/03-IMPLEMENTATION.md) | Code walkthrough |
| [04 - Challenges](learn/04-CHALLENGES.md) | Custom rules, IDE integration, extensions |

---

## 👨‍💻 Author

<div align="center">

<a href="https://github.com/iitking">
  <img src="https://github.com/iitking.png" width="110" height="110" style="border-radius:50%" alt="Nivesh Kumar Meena" />
</a>

### **Nivesh Kumar Meena**

**AI Architect · MLOps Engineer** | B.Tech Electrical Engineering, **IIT Roorkee**

*Building agentic AI systems, RAG pipelines and production-ready ML.*

<a href="https://www.linkedin.com/in/nivesh-kumar-meena-a31465221/"><img src="https://img.shields.io/badge/LinkedIn-0A66C2?style=for-the-badge&logo=linkedin&logoColor=white" alt="LinkedIn" /></a>
<a href="https://github.com/iitking"><img src="https://img.shields.io/badge/GitHub-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub" /></a>
<a href="mailto:niveshkr149@gmail.com"><img src="https://img.shields.io/badge/Email-D14836?style=for-the-badge&logo=gmail&logoColor=white" alt="Email" /></a>

<br/><br/>

⭐ **If you found this project useful, please give it a star!** ⭐

<sub>Open to AI/ML engineering opportunities and collaborations.</sub>

</div>

---

<div align="center">
  <sub>Made with ❤️ by <a href="https://github.com/iitking">Nivesh Kumar Meena</a> · © 2026 · AGPL-3.0 License</sub>
</div>
