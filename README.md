# Compact Footer

Show model, usage, cost, and Git status in a compact PiG footer.

Shows model and thinking level, token totals, cost, context usage, elapsed time, directory, and branch. Other extension statuses appear on a second line when present. Interactive TUI only.

## Install

Requires PiG and Go 1.26 or newer. If you already load a local copy of `compact-footer`, remove that entry before installing this package to avoid duplicate registrations.

```sh
pig install git:https://github.com/1mpossible-code/pig-compact-footer.git
```

## Check a checkout

```sh
(cd extensions/compact-footer && GOWORK=off go test -mod=readonly ./...)
pig install --validate-only .
```
