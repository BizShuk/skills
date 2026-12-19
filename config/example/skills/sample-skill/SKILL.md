---
name: sample-skill
description: Use when demonstrating how a skill is structured and discovered by skills-cli. Triggers on "sample skill", "example skill".
---

# Sample Skill

A minimal skill example showing standard YAML frontmatter (`name`, `description`) and actionable Markdown instructions.

## When to Use

- Testing `skills add` / `skills remove` / `skills update` against a local directory.
- Bootstrapping a new skill with the required frontmatter fields.

## Procedure

1. Read the user request and confirm the target scope.
2. Execute the minimal steps needed to satisfy the request.
3. Verify the result and report the outcome concisely.
