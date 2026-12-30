# Progress

**Current:** Phase 0 final step: GitHub Actions CI (`.github/workflows/ci.yml`)
- M0 COMPLETE: commit `7e184b6` pushed to GitHub
- M0 Step 3 done: cmd/main.go prints a line; `go run ./cmd`, `go vet`, `go build` pass; internal/ created (empty)
- M0 Step 1 done: Go 1.25.1, VS Code Go extension installed
- M0 Step 2 done: `go mod init github.com/KSHITISH05/GoLang_Cinema` → go.mod

## Done
- CLAUDE.md with tutor rules + product roadmap (Phases 0–10) + git visualization rule
- Phase 0 Step 1: git 2.49; global user.name, user.email, init.defaultBranch=main
- Phase 0 Step 2: .gitignore (Go builds, .env secrets, node_modules, editor files)
- Phase 0 Step 3: `git init` → `git add .` → first commit `797842d`
- Phase 0 Step 4: repo https://github.com/KSHITISH05/GoLang_Cinema, `git remote add origin`, logged in via `gh auth login`, `git push -u origin main` ✅

## Next
1. M0: `go version`, VS Code Go extension, `go mod init`, folders `cmd/` and `internal/` → commit + push
2. Phase 0 finish: GitHub Actions CI (`go vet`, `go build`, `go test -race`) → green check = Phase 0 exit

## Concepts learned
- git = snapshots (commits); GitHub = online copy
- 4 areas: Working Dir → (add) → Staging → (commit) → Local Repo → (push) → GitHub
- `git add <file>` stages one file; `git rm --cached` / `git restore --staged` unstage
- `git status` and `git log --oneline` only read; HEAD = "you are here"; a branch = a sticky note on a commit
- remote `origin` = saved nickname for the GitHub address; `-u` remembers the pairing
- GitHub rejects passwords in the terminal; log in with a browser (`gh auth login`)
- CRLF/LF warning on Windows is harmless
- `.` = "this folder and everything in it"; `git add` needs a path; always `git commit -m "msg"` (no -m opens Vim; `:q!` quits)
- ✏️ modified = tracked file changed; ❓ untracked = git has never seen it
- Go uses subcommands (`go version`), not flags (`--version`)
- package = one folder of .go files; `package main` + `func main()` = runnable program; `internal/` = private to this module
- Capital first letter = exported (public), e.g. fmt.Println; every `{` needs a `}`
- module = the whole project; `go.mod` holds its name (import path), Go version and dependencies
