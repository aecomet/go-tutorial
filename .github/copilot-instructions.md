# Copilot Instructions

## Scope
These instructions apply to the entire repository.

## Code Review Rules
- Prioritize correctness, security, and regression risk over style-only comments.
- Report findings in severity order: critical, high, medium, low.
- Include concrete file references and actionable fixes for each finding.
- If no major issues are found, explicitly state that and list any residual risks.
- Keep summaries short; findings come first.
- Always return review feedback in Japanese.

## Lint Rules
- Run or assume standard Go linting practices before suggesting code is complete.
- Prefer fixes that satisfy common linters without suppressing warnings.
- Avoid introducing unnecessary complexity just to silence lint.
- If lint cannot be run, clearly state that limitation and why.

## Format Rules
- Ensure Go code is formatted with `gofmt` conventions.
- Keep imports organized in standard Go format.
- Do not leave formatting-only noise in unrelated files.

## Commit Message Rules
- Before finalizing a commit message, verify it follows Conventional Commits.
- Use the pattern: `<type>(<scope>): <subject>` where useful.
- Prefer concise, imperative subjects.
- Common types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`.
- If the message does not conform, propose a corrected Conventional Commits message.
