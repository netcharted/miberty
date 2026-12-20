# Contributing

Start with [the backlog](TODO.md). For a design change, open an issue describing the operator's problem, a concrete example and how to test the result.

Use Go 1.25 or newer and Make. The race detector needs a supported platform and a C compiler. Run `make fmt` and `make check` before opening a pull request. See [AGENTS.md](AGENTS.md) for package boundaries and container checks.

Include a small regression test and document changes to configuration or behavior. Use synthetic hostnames and sanitized fixtures. Share vendor MIBs only if their redistribution terms permit it. Report security issues [privately](SECURITY.md).
