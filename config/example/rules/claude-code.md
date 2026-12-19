---
paths:
  - "src/**/*.go"
  - "cmd/**/*.go"
---

# Sample Claude Code Rule

Demonstrates Claude Code path-scoped rule format (`.claude/rules/<name>.md`).

## Field Reference

- `paths` (array of globs, optional): Restricts this rule to matching files. Omit `paths` to load the rule unconditionally across the project.

## Guidelines

- Keep changes minimal and scoped to the request.
- Follow existing repository conventions and shared utilities.
- Report unknowns or unverified claims explicitly.
