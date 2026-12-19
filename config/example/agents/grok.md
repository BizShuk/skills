---
name: sample-grok-agent
description: Minimal subagent example demonstrating Grok agent frontmatter fields and options.
model: inherit
tools:
  - read_file
  - search_files
  - run_command
---

# Sample Grok Agent

Demonstrates subagent definition for Grok (`~/.grok/agents/<name>.md` or `.grok/agents/<name>.md`).

> Note: Keep `name` and `description` as the core required fields; other fields are optional conventions.

## Responsibilities

- Execute the delegated task within the stated scope.
- Return a concise summary with verifiable evidence.
