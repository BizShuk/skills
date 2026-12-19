---
name: sample-agycli-skill
description: >-
  Use when demonstrating Antigravity CLI (agycli) SKILL.md frontmatter fields
  and directory layout. Triggers on "agycli skill sample".
---

# Sample Antigravity CLI Skill

Demonstrates `SKILL.md` for Antigravity CLI (`~/.agents/skills/<name>/SKILL.md` or `.agents/skills/<name>/SKILL.md`).

## Verified Frontmatter Fields

From `agy-customizations/docs/skills.md`:

- `name` (string, required): Unique lowercase, hyphenated identifier.
- `description` (string, required): Critical for progressive disclosure; the agent reads only `name` and `description` until activating the skill.

## Optional Directory Structure

- `scripts/` - Helper scripts and executables linked relatively.
- `examples/` - Reference implementations.
- `resources/` - Additional assets or templates.
- `references/` - Bulky docs read on demand to save context.

## Procedure

1. Prepare the environment using a helper script if needed.
2. Execute the workflow step by step.
3. Verify the output before reporting completion.
