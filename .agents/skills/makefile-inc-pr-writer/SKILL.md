---
name: makefile-inc-pr-writer
description: Generate structured Pull Request descriptions matching the `makefile-inc` organization style (based on git diff).
---

# Pull Request Description Generator (`makefile-inc`)

Generate a concise, structured PR description based on the current branch diff against `main`.

## Formatting Rules

1. **Language & Tone:** Technical English, direct bullet-point style, lowercase starts after bullet points (matching `makefile-inc/common` PR #29 and PR #30).
2. **Inline Code:** Wrap all function names, `INCLUDE_*` macros, environment variables, target names, and file paths in backticks (e.g., `` `INCLUDE_YAML_UTILS` ``, `` `DOCKER_IMAGE_BUILD_AND_PUSH` ``).
3. **Section Order:** Include ONLY sections that have actual changes in the diff, strictly in this order:
   - `**BREAKING CHANGES**:` (uppercase bold header with colon outside bold)
   - `Add:`
   - `Changes:` (or `Change:`)
   - `Fix:`
   - `Chore:`

## Exact PR Template

```markdown
**BREAKING CHANGES**:
- <description of removed/moved functions, changed signatures, or altered default behaviors>:
  - `<item_1>`
  - `<item_2>`

Add:
- bash function defines:
  - in `INCLUDE_<NAME>`:
    - `<func_name>` - <short description>
- to `<func_or_target>` bash functions/targets:
  - Next envs for configure <feature>:
    - `<ENV_NAME>=<val>` - <description>
- targets:
  - `<target/name>` - <short description>

Changes:
- `<func_or_target>` now <description of updated behavior>
- `<detail_of_output_or_redirection_change>`

Fix:
- <concise description of bug fix>

Chore:
- update `README.md` documentation
- <other maintenance tasks, tests, CI updates>
```

## Generation Steps
1. Run `git diff main...HEAD` (or inspect staged/branch commits).
2. Identify any renamed/removed public functions, targets, or changed return codes -> place under `**BREAKING CHANGES**:`.
3. Group new `INCLUDE_*` blocks, functions, targets, and env vars -> place under `Add:`.
4. Group behavior modifications -> place under `Changes:`.
5. Group bug fixes (escaping, edge cases, missing quotes) -> place under `Fix:`.
6. Group doc updates, test targets (`_test/*`), and internal refactoring -> place under `Chore:`.
