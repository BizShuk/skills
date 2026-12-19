---
name: sample-grok-skill
description: Use when demonstrating Grok SKILL.md frontmatter fields and options. Triggers on "grok skill sample".
argument-hint: "[target]"
user-invocable: true
disable-model-invocation: false
allowed-tools:
  - read_file
  - search_files
  - run_command
---

# Sample Grok Skill

Demonstrates `SKILL.md` frontmatter fields for Grok (`~/.grok/skills/<name>/SKILL.md` or `.grok/skills/<name>/SKILL.md`).

> Note: Keep `name` and `description` as the core required fields; other fields are optional conventions.

## Procedure

1. Read the user request and identify the target scope.
2. Apply only the minimal steps required.
3. Verify the result and summarize the outcome.
