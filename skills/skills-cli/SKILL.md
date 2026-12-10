---
name: skills-cli
description: Use when installing, removing, or listing agent skills and subagents with the Go `skills` CLI (bizshuk/skills) — `skills add` from a GitHub/GitLab repo, subpath, git URL, raw SKILL.md, tar.gz archive or local folder into Claude Code, Codex, Antigravity, OpenCode, Grok, Hermes or Pi; `skills remove`; or browsing agent sessions of the current folder with `skills session`. Triggers on: "skills add", "安裝 skill", "install this skill", "移除 skill", "remove skill", "skills session", "列出 session", "install skill to codex/grok".
metadata:
    source: https://github.com/bizshuk/skills
---

# skills CLI

## Overview

`skills` is a Go CLI (module `github.com/bizshuk/skills`) that discovers
`SKILL.md` skills and subagents in a target and copies them into each agent's
skill directory. It also lists the agent sessions tied to the current folder.

Install: `GOBIN=$HOME/.local/bin go install github.com/bizshuk/skills@latest`.

## Commands

| Command | Purpose |
| --- | --- |
| `skills add [target]` | Discover and install skills / subagents from a target |
| `skills remove` | Interactively delete installed skills and subagents |
| `skills session` | TUI list of agent sessions for the current directory |

### `skills add`

Target forms (one per line):

```bash
skills add owner/repo                    # GitHub repo
skills add owner/repo#v2                 # ref
skills add owner/repo/skills/foo         # subpath only
skills add https://github.com/owner/repo/tree/main/skills/foo
skills add https://gitlab.com/group/subgroup/repo
skills add https://git.example.com/team/repo.git   # git clone --depth 1
skills add https://raw.githubusercontent.com/owner/repo/main/skills/foo/SKILL.md
skills add https://example.com/pack.tar.gz
skills add ./local/plugins
```

| Flag | Meaning |
| --- | --- |
| `--global` | Install into user-level dirs (default) |
| `--project` | Install into project-level dirs under cwd |
| `--agent <name>` | Override detection; repeatable |
| `--depth <n>` | Max recursion depth (default `3`) |
| `--path <dir>` | Skills directory inside the source to scan (e.g. `plugins/x/skills`), recorded for `skills update` |
| `--yes` | Skip TUI, install everything detected to default agents |

Rules:

- A subpath that does not exist is an error; it never falls back to the whole repo.
- Single https files accept only `.tar.gz` / `.tgz` and `.md`.
- Private repos: `GITHUB_API_TOKEN` (GitHub), `GITLAB_TOKEN` / `PRIVATE_TOKEN`
  (GitLab). Without a token it falls back to local `git clone` (https, then SSH).
- Plugin manifests: `marketplace.json` → plugin `plugin.json` `skills` array.
  An entry is a path (`./skills/foo`) or a repo (`github:owner/repo`,
  `bizshuk/autop` when no such local path exists). Paths escaping the plugin
  directory are dropped.

### `skills remove`

Flags: `--agent` (repeatable), `--global`, `--project`, `--yes`
(check all and skip the y/N prompt — destructive, confirm with the user first).

### `skills session`

Lists sessions whose metadata points at the cwd (Claude, Codex, Grok). Keys:
`←/→` switch agent, `↑/↓` move, `Enter` open detail, `Esc`/`←` back,
`PageUp/PageDown` scroll timeline. It is a TUI: run it for the user, do not
drive it from a non-interactive shell.

## Agents and Install Paths

| Agent | project skills | user skills |
| --- | --- | --- |
| `claude-code` | `.claude/skills` | `~/.claude/skills` |
| `antigravity` / `antigravity-cli` | `.agents/skills` | `~/.agents/skills` |
| `codex` | `.agents/skills` | `~/.agents/skills` |
| `opencode` | `.agents/skills` | `~/.config/opencode/skills` |
| `hermes-agent` | (reads `~/.agents/skills`) | — |
| `grok` | `.grok/skills` | `~/.grok/skills` |
| `pi` | `.pi/skills` | `~/.pi/skills` |

Without `--agent`, an agent is pre-selected when its home dir exists
(`~/.claude`, `~/.codex`, `~/.grok`, ...).

## Common Mistakes

- Running `skills add` without `--yes` in a non-interactive shell: it opens a TUI.
- Expecting `--project` paths relative to the repo root: they are relative to cwd.
- Using `--yes` on `remove` without asking: it deletes every listed install.
