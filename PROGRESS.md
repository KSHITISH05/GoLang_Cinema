# Progress

**Current:** commit + push M5, then M6 (prove the race with goroutines, go test -race, fix with sync.RWMutex)
- M5 COMPLETE (Step 4 typed by Claude at my request): main.go wires store → service → handler; routes POST .../hold and GET .../seats; curl tests: [] / 201 / 409 / 400 / list ✅
- M5 Step 3 done (Claude typed it at my request): ListSeats, nil → [] so JSON is never null
- M5 Step 2b done (Claude typed it at my request): r.PathValue, errors.Is → 409, other error → 500, success → 201
- handler.go explanation comments now use //! (red), because custom Better Comments tags need a full VS Code restart
- M5 Step 2a done: holdRequest + Decode(&req) + 400 if user_id missing (explained in handler.go with //@ pink comments)
- M5 Step 1 done: Handler{svc *Service} + NewHandler
- M4 committed + pushed (374e039)
- M4 COMPLETE: Service.HoldSeat (status "held", 2-min ExpiresAt, returns (Booking, error)) + Service.ListBookings
- service.go comments colour-coded with Better Comments (.vscode/settings.json): //^ header, //# interface, //$ struct, //% NewService, //& HoldSeat
- M4 Step 1 done: BookingStore interface, Service{store BookingStore}, NewService (dependency injection)
- M2 committed (c840fa3), M3 committed + pushed (aba93ca)
- M3 COMPLETE: ListBookings(movieID) []Booking (range over map + append)
- M3 Step 2 done: Book(b) error, key "movieID:seatID", returns ErrSeatAlreadyBooked if taken
- M3 Step 1 done: MemoryStore{bookings map[string]Booking} + NewMemoryStore()
- M2 COMPLETE: Booking struct (SeatID string, ExpiresAt time.Time) + ErrSeatAlreadyBooked
- M1 COMPLETE: commit d310340 pushed; CI fix 47cc2ec (go build -o /dev/null)
- PHASE 0 COMPLETE: CI green on the M1 commit ✅
- M1 Step 4 done: main.go imports internal/utils and calls utils.WriteJSON with error check
- M1 Step 3 done (Claude typed it at my request): internal/utils/json.go WriteJSON(w, status, data) error
- M1 Step 2 done: Movie struct with json tags; GET /movies returns a JSON list
- M1 Step 1 done: ServeMux + `GET /movies` handler + ListenAndServe on :8080, tested with curl
- Phase 0: ci.yml pushed (commit bd103ec) but the run was stuck "queued". Check the Actions tab and close Phase 0 when it's green.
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
- (Planned) Phase 2 now includes TMDB live movie sync (now-playing movies, refreshed every 24h)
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
- ServeMux = router; route pattern "METHOD /path" needs the space (without it, "GET" is read as a host → 404)
- handler = func(w http.ResponseWriter, r *http.Request); `:=` = declare + assign; restart `go run` after edits
- struct + struct tags (`json:"id"` sets the JSON key); only Capital fields are encoded; slice literal `[]Movie{...}`
- json.NewEncoder(w).Encode(v) writes JSON into the reply; set the Content-Type header first
- own package = folder (internal/utils → package utils); func Name(params) ReturnType; `any` = any type
- Go has no exceptions: return `error` (nil = success); headers → WriteHeader(status) → body
- import own package by module path + folder; unused imports/variables = compile error
- `if err := f(); err != nil { }` = call + check in one line
- sentinel error: `var ErrX = errors.New("...")`, compare with `err == ErrX`; var because constants can't hold errors
- domain = core business types with no HTTP/Redis; seat IDs like "A1" are strings
- map[K]V = lookup table; always create it (nil map write = panic); NewXxx() = Go's constructor convention; return a pointer to share one value
- method = func with a receiver `(s *T)`; pointer receiver when it changes the value; s ≈ C++ this
- comma-ok lookup `v, ok := m[k]`; `_` throws a value away; return nil = success
- `for _, v := range m` loops a map (random order); `result = append(result, v)` (always assign back)
- interface = list of methods (a contract); types match it automatically; "accept interfaces, return structs"
- interfaces live where they're USED (service.go), not where implemented; no * on interface fields
- multiple return values `(Booking, error)`; return early on error; time.Now().Add(2 * time.Minute)
- business rules live in the Service, storage in the store, HTTP in handlers
- Decode(&req) reads JSON into a struct (opposite of Encode); `&` lets Decode fill OUR variable
- 400 Bad Request = client's mistake; write the error reply, then `return`
- r.PathValue("x") reads {x} from the route; errors.Is(err, ErrX) checks a sentinel; 201 Created, 409 Conflict, 500 Internal
- method value: pass h.HoldSeat (no ()) so the router calls it later; register routes BEFORE ListenAndServe
- module = the whole project; `go.mod` holds its name (import path), Go version and dependencies
