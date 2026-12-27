---
name: makefile-inc-readme-docs
description: Synchronize `README.md` documentation with `.mk` files in `makefile-inc` repositories.
---

# Updating `README.md` in `makefile-inc`

Whenever a variable, `define INCLUDE_*`, or target is added or modified in `.mk` files, update the corresponding section in `README.md` using the exact Markdown structure and spacing conventions of the repository.

## Formatting & Spacing Rules (CRITICAL)

1. **Paragraph Separation in Function Descriptions:**
   - Do NOT merge the entire function description into a single dense paragraph.
   - Separate distinct logical sentences/clauses (behavior summary, `stdout` output contract, `stderr` diagnostics note, and return codes) into **separate paragraphs divided by a blank line**, aligned to the indentation level of the list item (`4 spaces` under `- \`<func_name>\``).
   - If a function prints multiple fields or items to `stdout`, format them as a bulleted sub-list (`- item`) preceded by a colon.

2. **Arguments & Parameters Spacing:**
   - Place `Required.` or `Optional. By default <default>.` on its **own separate paragraph** (divided by a blank line) indented under the argument description (`6 spaces` under `- \`$1\``).
   - For file-based target parameters (`@##~ \$(CURDIR)/...`), place any bold prerequisite note (e.g., `**File should created before run target!**`) on its own separate paragraph divided by a blank line.

3. **No Escaped `\$` Inside Markdown Code Blocks:**
   - Inside fenced ```` ```Makefile ```` or ```` ```yaml ```` blocks in `README.md`, write `${INCLUDE_...}`, `$(MAKE)`, and `${{ ... }}` directly without backslash escaping (`\`).

## Section Placement Rules

1. **`### Variables`** (under `## Pre-definitions`):
   - Format: `- <VAR_NAME> - <description>. By default <default>. Can be redeclared with <OVERRIDE_VAR>.`

2. **`### Utils bash-functions includes`** (under `## Pre-definitions` or `### Definitions`):
   - Document every public `INCLUDE_*` block and its public functions.
   - Maintain a working `Example:` block at the end of the define section showing `include *.mk` and a target calling the functions with proper `$$` escaping for Bash variables.

### Exact Markdown Template for `INCLUDE_*`:
```markdown
- `INCLUDE_<NAME>` - add next sh functions:
  - `<func_name>` - <short summary>.

    <Detailed behavior description.>

    <Stdout/stderr contract (use a bulleted sub-list if multiple fields are printed).>

    Diagnostics are written to stderr.

    Returns `0` on success, `1` on error.

    **WARNING!** <Any critical warning, e.g., subshell/nameref caveats.>

    Arguments:
    - `$1` - <argument description>.

      Can be passed via env `<ENV_NAME>`

      Required.
    - `$2` - <argument description>.

      Optional. By default `<default>`

    Also, can be passed next envs:
    - `<ENV_NAME>=<val>` - <description>

    Example:
    ```Makefile
    include *.mk

    _test/<example>:
    	@${INCLUDE_<NAME>} \
    	...
    ```
```

3. **`## Targets`** (under the relevant `### <Category>` subheading):
   - Document every target that has a `##` help comment.
   - List all `@##~` parameters under `Params:`.

### Exact Markdown Template for Targets:
```markdown
- `<target/name>` - <target description>.

  **WARNING! <Any critical warning, e.g., recursive \$(MAKE) requirement!>**

  Params:
  - `<PARAM_NAME>` = *<PLACEHOLDER>* - <description>.

    Required.
  - `<OPT_PARAM>` = *<PLACEHOLDER>* - <description>.

    Optional. By default `<default>`

    Example:
    ```Makefile
    <example/usage>: export <PARAM_NAME> = <value>
    <example/usage>: ## <description>
    	@$(MAKE) <target/name>
    ```
```
