# Contributing to ModelMap

Thanks for your interest in improving ModelMap! Issues and pull requests are
welcome.

## ⚠️ Responsible use

ModelMap is a security tool. **Only scan systems you own or are explicitly
authorized to assess.** When you open an issue or PR:

- Do **not** include real target IPs, hostnames, credentials, or any data /
  secrets captured from a system you do not own. Use the bundled lab
  (`ai_lab/`) or redact.
- Do not submit output that shows unauthorized scanning.

## Reporting a bug

Open a [GitHub issue](../../issues/new/choose) and include:

- What you ran (the exact `modelmap` command and flags).
- What you expected vs. what happened (paste the relevant output — redacted).
- Your environment: OS, `go version`, and the ModelMap version or commit
  (`git rev-parse --short HEAD`).

If the bug is a security vulnerability **in ModelMap itself**, please avoid
posting exploit details publicly — open a minimal issue asking for a private
contact, or note it clearly.

## Requesting a feature / a new service

Open an issue describing the service or capability and why it's useful (a link
to the service's docs helps a lot for adding a detector).

## Development

```sh
go build -o modelmap ./cmd/modelmap
go vet ./cmd/modelmap/...
go test ./cmd/modelmap/detection/
gofmt -l cmd/modelmap/        # should print nothing
```

Live tests run only against a lab you deploy:

```sh
MODELMAP_LAB=<ip> go test ./cmd/modelmap/detection/ -run TestLiveLab -v
```

## Code style

- Keep it simple and readable — clarity over cleverness. Favor clear names and
  short functions a newcomer can follow.
- `gofmt` everything.
- **Add, don't rewrite.** New detectors are additive: don't change existing,
  working detectors unless you're fixing a bug in them.

### Adding a new service detector

1. **Identify:** add `cmd/modelmap/detection/<service>.go` with a
   `check_for_<service>_service(body []byte, header http.Header) bool`, then
   register it in `router.go` (`services` list) with its probe path.
2. **Enumerate (optional):** add `enum_<service>.go` with
   `enumerate<Service>(client *http.Client, base string) Finding`, then add it
   to the `enumerators` map in `enum.go`.
3. Enumeration is **read-only** — list data and report the compromise surface,
   but never run code, write, or exploit on the target.

## Pull requests

1. Fork and create a branch.
2. Make your change; run the build/vet/test/gofmt commands above.
3. Open a PR describing what changed and why. Keep PRs focused.

By contributing, you agree your contributions are licensed under the project's
[MIT License](LICENSE).
