# 📦 initzr

A command-line tool written in Go to initialize Spring Boot projects directly from your terminal — no browser needed.

## ✨ Features

- **Interactive step-by-step wizard** — navigate each option with arrow keys and confirm with Enter
- **Live metadata from start.spring.io** — build tools, Spring Boot versions, Java versions, and dependencies are always up to date
- **Instant dependency search** — type to filter the full dependency catalog in real time; already-selected items are removed from the list automatically
- **Flexible project config** — choose build tool (Maven, Gradle Groovy, Gradle Kotlin), language, packaging, and configuration file format (Properties or YAML)
- **Smart defaults** — package name is auto-derived from the group and artifact you enter
- **Zero setup** — downloads and extracts the project zip directly into your current directory; the project folder is named after the artifact

## 🚀 Installation

### Install from package

Pre-built packages for Windows, macOS, and Linux are found on the [Releases](https://github.com/mathstylish/initzr/releases) page. After that, place the executable in your operating system's PATH.

### Using go

```bash
go install github.com/mathstylish/initzr@latest
```

> **Note:** make sure `$(go env GOPATH)/bin` is in your PATH.

## Usage

```bash
initzr
```

You will be guided by prompts to set up your project step by step.

![CLI usage demo](./assets/usage_example.gif)

The project will be downloaded and extracted to the directory where you ran the `initzr` command. The directory name is the same as the one defined in the project **artifact**.
