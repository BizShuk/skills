---
name: sample-claude-code-skill
description: Use when demonstrating all Claude Code SKILL.md frontmatter fields and options. Triggers on "claude skill sample".
argument-hint: "[target] [options]"
disable-model-invocation: false
user-invocable: true
allowed-tools: Read, Grep, Glob, Bash
model: sonnet
context: fork
agent: Explore
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "echo pre-tool check"
---

# Sample Claude Code Skill

Demonstrates all standard Claude Code `SKILL.md` frontmatter fields and options.

## Field Reference

- `name`: Unique skill identifier (lowercase, hyphenated).
- `description`: Description used by Claude to decide when to load the skill.
- `argument-hint`: Shown in autocomplete when invoking `/skill-name <args>`.
- `disable-model-invocation`: Set `true` to prevent automatic invocation by Claude.
- `user-invocable`: Set `false` to hide the skill from the `/` slash command menu.
- `allowed-tools`: Comma-separated list or YAML list of tools allowed without prompting.
- `model`: Model override (`sonnet`, `opus`, `haiku`, etc.).
- `context`: Set `fork` to run the skill inside an isolated subagent context.
- `agent`: Subagent type to use when `context: fork` is set.
- `hooks`: Lifecycle hooks scoped to this skill.

## Procedure

1. Inspect `$ARGUMENTS` for the target.
2. Execute the requested workflow using allowed tools.
3. Return a concise, verified summary.
