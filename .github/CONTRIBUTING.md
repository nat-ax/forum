# Contributing to Literary Lions Forum

To keep our collaboration smooth, prevent merge conflicts, and maintain clean code, please read and follow this guide before starting on any task.

## Contribution Workflow

### 1. Pick Up a Task

You can find tasks assigned to you here: https://github.com/nat-ax/forum/issues/views

### 2. Update Your Local `main`

Before creating a new branch, remember to `git pull` on your local `main` branch to make sure it is up to date.

### 3. Create a Feature Branch

Create a feature branch off `main` branch with a clear, descriptive name.  
Optionally, you can use `type` and `scope` as a prefix.

Format: `<type>/<scope>/<short-description>`

Common types:

- `feat/`: for new features and modules
- `fix/`: for bug fixes
- `test/`: for writing or updating tests
- `refactor/`: for code refactoring
- `style/`: for frontend UI and styling

Examples:

- `feat/database/schema-migration`
- `fix/session/cookie-expiration`
- `style/responsive-navbar`

### 4. Develop

- Write clean, readable code and keep functions focused.
- Write core functions' docstrings.
- Write unit tests for new logic if applicable.
- Test your changes locally.

### 5. Run Checks

Before committing your work, run the unified check:

```bash
make check
```

This automatically runs:

1. `fmt-check` (verifies formatting)
2. `vet` (checks for common Go bugs)
3. `test` (runs all tests if any test files are present)
4. `build` (verifies binary compiles cleanly)

> **Tip**: If `fmt-check` fails, run `make fmt` to automatically format all your files.

### 6. Commit

Write clear, meaningful commit messages. It is recommended to follow the **Conventional Commits** format:

```text
<type>(<optional scope>): <short description in present tense>
```

#### Commit Types

| Type            | Purpose                                              | Example                                             |
| :-------------- | :--------------------------------------------------- | :-------------------------------------------------- |
| **`feat:`**     | A new feature                                        | `feat: add post creation form`                      |
| **`fix:`**      | A bug fix                                            | `fix: prevent empty comments submission`            |
| **`refactor:`** | Code restructuring (no logic or feature change)      | `refactor: split user handlers into separate files` |
| **`test:`**     | Adding or updating unit/integration tests            | `test: add tests for like/dislike toggle logic`     |
| **`style:`**    | Formatting, UI styling, CSS tweaks (no logic change) | `style: update forum font and navbar colors`        |
| **`build:`**    | Changes affecting build tools or dependencies        | `build: add Makefile with check target`             |
| **`ci:`**       | Changes to GitHub Actions workflows                  | `ci: add branch push validation workflow`           |
| **`docs:`**     | Documentation only changes                           | `docs: add ERD diagram to README`                   |
| **`chore:`**    | General maintenance & housekeeping                   | `chore: update .gitignore`                          |

#### Using Scopes (Optional)

- `feat(auth): hash password with bcrypt`
- `fix(vote): prevent concurrent like and dislike`
- `build(make): output binary to bin/forum`
- `test(session): verify 24h cookie expiration`

### 7. Push Your Branch & Open a Pull Request

1. Push your branch to GitHub
2. Go to GitHub and click **"Compare & pull request"**.
3. Ensure the base branch is **`main`**.
4. GitHub will automatically load the PR template.
   Fill it out:
   - Describe the changes
   - Link the related task, for example: `Closes Task: #12`
   - Add screenshots if applicable

### 8. Code Review & Merging

1. **Automated CI**: GitHub Actions will automatically verify your code with `make check`.
2. **Review (2 Approvals)**: Both teammates must review your PR, check logic/error handling.
3. **Author Merges**: Once CI checks are successfully passed and you have **2 approvals**, **the PR author merges the PR into `main`**, select **"Squash and merge"** when merging so our Git commit history stays clean and linear, and delete the feature branch.

## Makefile Cheat Sheet

| Command          | What it does                                            |
| :--------------- | :------------------------------------------------------ |
| `make run`       | Starts the forum locally (`http://localhost:8080`)      |
| `make test`      | Runs all tests                                          |
| `make vet`       | Inspects Go code for common bugs                        |
| `make fmt`       | Auto-formats all `.go` files with `gofmt`               |
| `make fmt-check` | Verifies all files are formatted (used in CI)           |
| `make build`     | Compiles the binary to `bin/forum`                      |
| `make check`     | Runs all 4 checks (`fmt-check`, `vet`, `test`, `build`) |
| `make clean`     | Deletes app's binary and local databases                |
| `make help`      | Displays list of all available make commands            |

---

Happy coding!

Authored by: [Natalia Kim](https://github.com/nattikim)
