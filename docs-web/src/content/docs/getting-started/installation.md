---
title: Installation
description: Install Goalchemy, understand the source toolchain, and prepare target runtimes.
sidebar:
  order: 2
---

## Install the compiler

Download the archive for your OS and CPU from [GitHub Releases](https://github.com/eugenioenko/goalchemy/releases/latest).
Use `amd64` for x86-64 and `arm64` for Apple silicon or other 64-bit Arm machines.
Compare the archive's SHA-256 digest with `SHA256SUMS`, extract it and put
`goalchemy` (Windows: `goalchemy.exe`) on your `PATH`.

Run `goalchemy help`, `goalchemy doc` and `goalchemy init` without Go or network
access. Checking, transpiling and generating SDK documentation use Go 1.27.1.
Install that toolchain in advance for offline use, or allow Go to download it.

## Install from Go source

The repository selects Go 1.27.1 as its reference toolchain. Use that toolchain, or a Go installation permitted to download the toolchain selected by the module.

```sh
go install github.com/eugenioenko/goalchemy/cmd/goalchemy@latest
goalchemy version
```

The executable is installed in `GOBIN`, or `$(go env GOPATH)/bin` when `GOBIN` is unset. Put that directory on your `PATH` if your shell cannot find `goalchemy`.

For a repeatable installation, replace `@latest` with a release tag and pin the Goalchemy module dependency in your source project to the same release.

## Build a checkout

```sh
git clone https://github.com/eugenioenko/goalchemy.git
cd goalchemy
go build -o bin/goalchemy ./cmd/goalchemy
./bin/goalchemy version
```

Commands in these docs use `goalchemy` on `PATH`. From a checkout, `go run ./cmd/goalchemy` also runs the local compiler.

## Start from the bundled SDK

```sh
goalchemy init hello-sdk
cd hello-sdk
goalchemy check
goalchemy build
```

Keep the local `.goalchemy/` module with the source. This project uses the
bundled libraries without fetching a separate Goalchemy dependency.

## Prepare a source module

The compiler's toolchain and the source language version serve different purposes. Goalchemy source modules must declare Go 1.25 or earlier, even when you use the newer reference compiler.

```sh
mkdir hello && cd hello
go mod init example.com/hello
go mod edit -go=1.25
go get github.com/eugenioenko/goalchemy@latest
```

Add the module dependency for programs that import Goalchemy packages. Source is checked for Linux amd64 with cgo disabled. The [language specification](/language/specification/) defines the complete source profile.

## Install the tools for your target

Generating source does not install the target runtime or its native dependencies. To execute the result, install the tools listed in the [target overview](/targets/). A Python or TypeScript installation is enough to follow the quick start for its corresponding target.

Compiler contributors can use the repository's pinned Linux x86_64 toolchain and CI bootstrap scripts. See [compiler CI](/internals/ci/) for the full prerequisites; these are broader than the tools needed for one generated application.
