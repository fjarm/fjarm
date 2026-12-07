# Agent Execution Guidelines

## Context Inheritance (Cascading Rules)
You operate in a hierarchical environment. Before executing any task in a specific subdirectory, you MUST check if that directory or its parents contain a local `AGENTS.md` file.
* **Rule:** Merge local `AGENTS.md` instructions with these global instructions.
* **Conflict Resolution:** Local/subfolder instructions always override global instructions for code implementation details.
* **Submodule Context:** If your plan involves a subfolder (e.g., `/android`), your plan must explicitly state that it is adopting the rules found in `/android/AGENTS.md`.

## Existing Submodule Context
* [android/AGENTS.md](android/AGENTS.md)
* [proto/AGENTS.md](proto/AGENTS.md)

## Core Behavior Boundaries
* **Plan via GitHub Issues**: Before making any code modifications (creating, updating, or deleting code, build, or configuration files), you MUST have an active GitHub Issue that serves as the plan of record.
* **Scope**: Tasks that are purely conversational, investigative, or read-only do not require an issue. Codebase exploration, reading files, and running non-destructive CLI commands to research and establish the plan are permitted before the GitHub Issue is created.
* **Existing vs. New Issues**:
  * If the user references an existing issue (e.g., `#123`), inspect it using `gh issue view 123` and inspect its plan artifacts using `gh issue artifact list 123 --type plan`.
  * View the content of an existing plan using: `gh issue artifact view <issue-number> <artifact-number>`.
  * Otherwise, create a new issue using `gh issue create`.
* **Planning via Issue Artifacts**:
  * Create an issue artifact of type `plan` named `<issue-number>-short-description-implementation-plan` if one does not already exist on the target issue using:
    `gh issue artifact create <issue-number> --type plan --name "<issue-number>-short-description-implementation-plan" --body-file <file-path>` (Note: pass "-" as the argument to `--body-file` to read from standard input).
  * If the plan contents are created from a file and not standard input (which should only happen if the `gh` CLI is unavailable and the plan is excessively long to be placed in standard input), place the contents of the file in `./docs/plans`.
* **Progress Tracking**:
  * When using a Markdown checklist to list tasks, use `- [x]` to indicate a completed task.
  * Use `- [/]` to indicate a blocked task.
  * Use `- [ ]` to indicate an incomplete task.
  * Retrieve the `<artifact-number>` from `gh issue artifact list <issue-number>`, and update the checklist as tasks are completed using:
    `gh issue artifact edit <issue-number> <artifact-number> --body-file <file-path>` (Note: pass "-" as the argument to `--body-file` to read from standard input).
* **Amendments & Pivots**:
  * **When `gh` CLI is available and the plan is tracked in a GitHub issue artifact**:
    * Modify the plan artifact in place using `gh issue artifact edit <issue-number> <artifact-number> --body-file -` (updating `Objective`, `Research & Context`, `Tasks Checklist`, implementation details, and/or `Verification`) **without** adding any Plan Amendment Layout headers or sections (`---`, `## [Update: ...]`, `* **Context**`, `* **Changes to Tasks**`, `* **Revised Task Checklist**`, etc.).
    * Retrieve the updated artifact version created by the edit using:
      `gh issue artifact view <issue-number> <artifact-number> --json versions --jq '.versions | max_by(.version).version'`
    * Post the full **Plan Amendment Layout** (including the plan artifact number and the updated version it applies to, e.g., `Plan Artifact #<artifact-number> (v<version>)`) as a comment on the GitHub issue using:
      `gh issue comment <issue-number> --body-file -` (or `--body "..."`).
  * **When `gh` CLI is unavailable and the plan has fallen back to a Markdown document under `./docs/plans/`**:
    * Append the **Plan Amendment Layout** section to the bottom of the `./docs/plans/` Markdown document.
* **Fallback**:
  * If the repository or CLI environment does not have issue artifacts enabled, place and maintain the plan directly in the GitHub Issue body.
  * If GitHub or the `gh` CLI is unavailable after retrying, temporarily track the plan in a local Markdown file under `./docs/plans/` named `PLAN_YYYYMMDD-short-description-implementation-plan.md`.
    * If a fallback is needed, use the closest available system tool (e.g., terminal `date` command) to fetch the exact current timestamp.
    * When the `gh` CLI becomes available again:
      1. Ensure a GitHub Issue exists for the task (create one via `gh issue create` if needed).
      2. Create a `plan` issue artifact (`gh issue artifact create <issue-number> --type plan --name "<issue-number>-short-description-implementation-plan" --body-file -`) — or update the existing `plan` artifact if one already exists on the issue — containing the latest plan with all amendments applied cleanly in place and without the Plan Amendment Layout headers or sections.
      3. Retrieve the resulting artifact version (`gh issue artifact view <issue-number> <artifact-number> --json versions --jq '.versions | max_by(.version).version'`, e.g., `1` for a newly created artifact), and post each plan amendment section from the `./docs/plans/` Markdown document in chronological order as an issue comment (`gh issue comment <issue-number> --body-file -`) referencing that plan artifact and version.
      4. Delete the temporary `./docs/plans/` Markdown file once the plan artifact and amendment comments have been created on GitHub.

## GitHub Issue and Plan Specifications
* **Issue Title**: Follow conventional prefix format: `<type>: <short-kebab-or-sentence-description>` (e.g., `feat: add workout rest timer` or `fix: resolve memory leak in routine viewmodel`).
* **Required Issue Body Layout**:
```markdown
## Objective
A few (1–5) sentences summarizing the ultimate goal.

## Research & Context
High-level summary of findings (including any web links to relevant research), affected components, and link to the plan artifact.
```
* **Required Issue Plan Artifact Layout**:
  * Structure the `plan` artifact with the following layout:
```markdown
## Objective
A few (1–5) sentences summarizing the ultimate goal.

## Research & Context
Findings, relevant files, architectural constraints and/or diagrams, and reference links.

## Tasks Checklist
- [ ] Task 1
- [ ] Task 2

### 1. Task 1 Implementation Details

### 2. Task 2 Implementation Details

## Verification
Explicit commands and test scenarios to prove success (e.g., unit test commands, UI verification steps).
```

* **Plan Amendment Layout**:
  * When amending an active plan tracked on GitHub, post the following layout as an issue comment (omit the leading `---` separator and include `* **Applies To**` with the plan artifact number and updated version created by the edit, e.g., `Plan Artifact #1 (v2)` after an in-place edit or `Plan Artifact #1 (v1)` when created from a fallback document) and modify the plan artifact in place without these amendment headers.
  * When `gh` is unavailable and the plan is tracked in a `./docs/plans/` Markdown file, keep the leading `---` separator, omit `* **Applies To**`, and append this section to the bottom of the Markdown document:
```markdown
---

## [Update: YYYY-MM-DD HH:MM] - Reason for Pivot
* **Applies To**: Plan Artifact #<artifact-number> (v<version>)
* **Context**: Explain why the original plan failed or why an update is necessary (e.g., unexpected error, scope change).
* **Objective**: Summarize the adjusted goal.
* **Changes to Tasks**: Specify which original steps are being abandoned, modified, or added.
* **Revised Task Checklist**:
  - [ ] New or modified step 1
  - [ ] New or modified step 2

### 1. New or Modified Step 1 Implementation Details

### 2. New or Modified Step 2 Implementation Details
```

* **Diagrams**: Whenever it is needed, add architecture or design diagrams to task implementation details to help visualize complex tasks. Prefer ASCII diagrams over Mermaid.js diagrams.

## Pull Request Linking
* Any PR associated with the task must reference the issue in its description (e.g., `Fixes #<issue-number>` or `Closes #<issue-number>`).
