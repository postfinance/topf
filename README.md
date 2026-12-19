# TOPF - Talos Orchestrator by PostFinance

<img src="docs/assets/logo.svg" alt="TOPF logo" width="200">

[![Go Version](https://img.shields.io/github/go-mod/go-version/postfinance/topf)](https://go.dev/)
[![License](https://img.shields.io/github/license/postfinance/topf)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/postfinance/topf)](https://goreportcard.com/report/github.com/postfinance/topf)
[![Latest Release](https://img.shields.io/github/v/release/postfinance/topf)](https://github.com/postfinance/topf/releases/latest)

TOPF manages [Talos](https://www.talos.dev/) clusters from a folder of small
YAML files that you keep in Git. A single binary bootstraps, configures,
upgrades and resets all nodes of a cluster. Tested with Talos 1.14 and 1.15.
Older versions likely work, but are not tested.

**[Full Documentation](https://postfinance.github.io/topf)**

[![demo](https://asciinema.org/a/yg1XKJYpwIJUdJZT.svg)](https://asciinema.org/a/yg1XKJYpwIJUdJZT)

## Installation

### Homebrew

```bash
brew install postfinance/tap/topf
```

### Go Install

```bash
go install github.com/postfinance/topf/cmd/topf@latest
```

### Binary Download

Download the latest binary from [GitHub Releases](https://github.com/postfinance/topf/releases/latest).

### Container Image

```bash
docker pull ghcr.io/postfinance/topf
```

## Getting Started

Follow the [Getting Started](https://postfinance.github.io/topf/latest/getting-started/)
guide to create your first cluster, or have a look at the [example](example/).
