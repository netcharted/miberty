# Working on MIBerty

These instructions apply to the entire repository. Read README.md for implemented behavior and TODO.md for the next testable change. Keep documentation and identifiers in English.

## Boundaries

- Keep SNMP read-only. Poll only explicitly configured devices. Tests use local fixtures or mocks and must work without a real network device.
- Keep credentials, real addresses, community strings, private MIBs and databases out of Git, logs and exported configuration.
- Treat uploaded MIBs as untrusted input. Bound parsing work, resolve imports locally and never execute generated code.
- Preserve the entire OID index, units and sample quality. Do not infer a sensor location from its temperature.
- Keep the core offline-capable. Integrations are optional. Prefer the standard library and justify dependencies in the pull request.

## Development loop

1. Pick a small acceptance criterion and add a regression test.
2. Keep startup in cmd/miberty and implementation in internal packages. Avoid speculative abstractions.
3. Run `make fmt` and `make check`. For packaging changes also run `docker compose config --quiet`, build, probe /readyz and tear down.
4. Update README.md and CHANGELOG.md for user-visible changes. Mark tasks complete only with evidence.
5. Report checks performed and any missing tools. Keep commits focused and preserve unrelated changes.

Do not publish images, push to remotes or change licensing without maintainer approval.

Use a project identity for both author and committer. Check the complete outgoing history for personal metadata before push. Examples use reserved domains and synthetic IDs only.
