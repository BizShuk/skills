---
description: Sample Antigravity CLI (agycli) rule demonstrating supported metadata and limits.
trigger: model_decision
---

# Sample Antigravity CLI Rule

Demonstrates rule format for Antigravity CLI (`GEMINI.md`, `AGENTS.md`, or `.agents/rules/*.md`).

## Verified Behavior & Fields

From `agy-customizations/SKILL.md` and `agy-customizations/docs/rules.md`:

- `description` (or `summary`): Optional leading YAML metadata extracted without modifying file content.
- `trigger`: `always_on` loads unconditionally; `model_decision` uses progressive disclosure.
- Standalone `GEMINI.md` / `AGENTS.md` files are always active for their directory scope.
- Per-file cap: `24 KB` (`24,000` bytes).
- Aggregate budget: `20,000` tokens across always-on and global rules (`defaultRulesBudget`).

## Guidelines

- Keep rules concise and scoped to the directory where they live.
- Use `@[label](path)` includes sparingly to stay within the 24 KB cap.
