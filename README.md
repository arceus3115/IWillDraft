# IWillDraft

**Hard Fearless `Bo3`/`Bo5` Series Scouting, 5-Minute Inter-Game Huddle, and Riot-Compliant Stage Binder** built on official GRID esports data.

* **Augment Staff, Never Autopilot:** Replaces fragile coaching spreadsheets with Fearless pool-cliff alerts (`<=1` practiced pick remaining), decoupled 2026 First Selection (`Map Side` vs `First Pick`) conditional opening trees, and human-authored contingent playbooks.
* **5-Minute Huddle Diff:** Streams `.jsonl.zst` GRID match telemetry and optional live Series State API parity checks to surface newly triggered pool cliffs, verified `GD@15`, reconciled first-dragon 2-minute gold swings, and timestamped VOD review windows.
* **Riot-Compliant Stage Sheet:** Compiles Fearless locks (`0–40`), active draft lines, opponent cliff triggers, and pinned huddle notes into a crisp monochrome 1-page US Letter sheet (`@media print`).

## Repository Layout

* `app/`: Next.js App Router pages (`/`, `/series/[seriesId]`) and `/api/[...path]` reverse proxy to the Go backend.
* `components/`: Coaching workspace modules (`SeriesHeader`, `FearlessLockStrip`, `PoolCliffBoard`, `OpeningTreeExplorer`, `PlaybookBuilder`, `HuddleDiffPanel`, `StageSheetPrintView`, `EvidenceDrawer`).
* `lib/`: Shared TypeScript domain contracts, API client, playbook store/Stage Sheet builder, and formatters (`lib/*.test.ts`).
* `backend/`: Go 1.25 analytics & GRID API service (`cmd/iwilldraft-api`, `internal/griddata`, `internal/fearless`, `internal/huddle`, `internal/api`).
* `experiments/` & `prototypes/`: Preserved exploratory research and backtests.

## Local Quick-Start

Keep the official GRID starter checkout **outside** this repository (e.g., `../stl-hackathon-2026-grid-starter`) so licensed GRID data is never committed.

1. **Start the Go analytics backend:**
   ```sh
   export STL_DATA_DIR=/path/to/stl-hackathon-2026-grid-starter
   # Optional: export GRID_API_KEY from your local .env to enable live GRID Series State parity checks

   cd backend && GOWORK=off go run ./cmd/iwilldraft-api
   ```
   The API server listens on `http://127.0.0.1:8080` by default.

2. **Start the Next.js coaching frontend:**
   ```sh
   npm install
   npm run dev
   ```
   Open `http://localhost:3000` for pre-match series prep, or jump directly to a series huddle (e.g., `http://localhost:3000/series/2953533`).

## Verification

```sh
# Go backend (race-tested unit + HTTP integration suite + static checks)
cd backend && GOWORK=off go test -count=1 -race ./... && GOWORK=off go vet ./...

# Frontend & shared domain logic
npm test && npm run typecheck && npm run build
```

## Local Git setup

Enable the versioned pre-commit hook from the repository root after cloning:

```sh
git config --local core.hooksPath .githooks
```

The hook checks staged files for credential filenames, common token formats, private keys, and literal `GRID_API_KEY` values. It also checks for whitespace errors and conflict markers. Secret findings show filenames only. The GitHub Actions workflow runs the same secret scan over the checked-out files on pushes and pull requests.

## GRID SDK

The [GRID Go client](https://github.com/arceus3115/grid-framework) is maintained in its own repository. Add it as a dependency from your Go module directory.

```sh
go get github.com/arceus3115/grid-framework@v0.1.0
```

Keep `GRID_API_KEY` in your server environment or an ignored local `.env` file. The [environment template](.env.example) lists the variable, and the [SDK setup guide](https://github.com/arceus3115/grid-framework#prerequisites) shows how to export it for Go.

## Hackathon Requirements 
### Macro Scouting & Draft Management System
- A competitive League of Legends coaching platform that eliminates spreadsheet chaos, elevates macro strategy, or accelerates pre-match preparation
- GRID data
### Technological Implementation
Does the project reflect genuine effort and a working, non-trivial implementation?
### Design
Does the project deliver a complete, coherent product experience, not just a technical proof of concept?
### Potential Impact
Does the project make a credible, specific case for solving a real problem for a real audience, and does the solution actually address that problem based on what's demonstrated?
### Quality of the Idea
How creative and novel is the concept and does the project differ from existing concepts?
