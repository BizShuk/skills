---
name: sample-claude-code-agent
description: Minimal subagent example demonstrating all Claude Code agent frontmatter fields and options.
tools: Read, Grep, Glob, Bash, Edit, Write
disallowedTools: WebFetch, WebSearch
model: sonnet
permissionMode: default
skills:
  - sample-claude-code-skill
maxTurns: 20
memory: project
background: false
isolation: worktree
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "echo pre-tool check"
---

# Sample Claude Code Agent

Demonstrates all standard Claude Code subagent frontmatter fields (`~/.claude/agents/<name>.md` or `.claude/agents/<name>.md`).

## Field Reference

- `name`: Unique subagent identifier.
- `description`: When Claude should delegate to this subagent.
- `tools`: Allowed tools (inherits all if omitted).
- `disallowedTools`: Explicitly denied tools.
- `model`: Model alias (`sonnet`, `opus`, `haiku`, `inherit`).
- `permissionMode`: `default`, `acceptEdits`, `dontAsk`, `bypassPermissions`, `plan`.
- `skills`: Skills preloaded into this subagent's context.
- `maxTurns`: Maximum agentic turns before stopping.
- `memory`: Persistent memory scope (`user`, `project`, `local`).
- `background`: Set `true` to run as a background task.
- `isolation`: Set `worktree` to run in an isolated git worktree.
- `hooks`: Lifecycle hooks scoped to this subagent.
