# Compact Footer

Show model, usage, cost, and Git status in a compact PiG footer.

**What it replaces:** PiG’s default footer in the interactive TUI. The compact renderer shows the model and thinking level, token totals, cost, context usage, elapsed time, directory, and Git branch. Other extensions’ statuses appear on a second line when present. It does not change any model or agent behavior.

## Install

Requires PiG and Go 1.26 or newer. If you already load a local copy of `compact-footer`, remove that entry before installing this package to avoid duplicate registrations.

```sh
pig install git:https://github.com/1mpossible-code/pig-compact-footer.git
```

Restart PiG in a terminal. Use only one footer-rendering extension at a time. To restore the default footer, remove this package with `pig remove git:https://github.com/1mpossible-code/pig-compact-footer.git` and restart PiG.

## Check a checkout

```sh
(cd extensions/compact-footer && GOWORK=off go test -mod=readonly ./...)
pig install --validate-only .
```
