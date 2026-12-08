# IWillDraft

**Hard Fearless `Bo3`/`Bo5` Series Scouting, 5-Minute Inter-Game Huddle, and Riot-Compliant Stage Binder** built on official GRID esports data.

* **Augment Staff, Never Autopilot:** Replaces fragile coaching spreadsheets with Fearless pool-cliff alerts (`<=1` practiced pick remaining), decoupled 2026 First Selection (`Map Side` vs `First Pick`) conditional opening trees, and human-authored contingent playbooks.
* **5-Minute Huddle Diff:** Streams `.jsonl.zst` GRID match telemetry and optional live Series State API parity checks to surface newly triggered pool cliffs, verified `GD@15`, reconciled first-dragon 2-minute gold swings, and timestamped VOD review windows.
* **Riot-Compliant Stage Sheet:** Compiles Fearless locks (`0–40`), active draft lines, opponent cliff triggers, and pinned huddle notes into a crisp monochrome 1-page US Letter sheet (`@media print`).

---

## Quickstart

### 1. Prerequisites
* **Go `1.25+`**
* **Node.js `22+`** (with `npm`)
* **`zstd`** CLI available on `PATH` (used to stream `.jsonl.zst` feeds without bulk decompression)
* **`git`**

### 2. One-Command Setup
Run the idempotent setup script from the repository root:
```sh
./scripts/setup.sh
```
*(or `npm run setup`)*

This verifies prerequisites, enables the local `.githooks` secret scanner, creates `.env` from [`.env.example`](.env.example) if missing, sparse-clones the external GRID starter archive (`lol` and `meta`) outside the repository at `../stl-hackathon-2026-grid-starter`, installs `npm` packages, and downloads Go dependencies.

> **Custom data path or live GRID parity:** Edit `.env` (git-ignored) or pass `--data-dir /path/to/stl-hackathon-2026-grid-starter` to `./scripts/setup.sh`. To enable **Verify Live GRID Parity**, add your `GRID_API_KEY` to `.env` (archive-only mode works without it). Run `./scripts/env.sh --check` *(or `npm run env:check`)* anytime to inspect and validate your resolved configuration.

### 3. Start Locally (One Terminal)
```sh
./scripts/dev.sh
```
*(or `npm run dev:all`)*

This loads `.env`, starts `iwilldraft-api`, waits for `/api/health`, and launches the Next.js coaching workspace. Press `Ctrl+C` to stop both services cleanly.

<details>
<summary>Running services separately or configuring environment variables</summary>

* **Backend only:** `./scripts/backend.sh` *(or `npm run dev:backend`)*
* **Frontend only:** `npm run dev`
* **Load `.env` into your current shell:** `source scripts/env.sh`

Variables supported in `.env` (shell exports take precedence):
* `STL_DATA_DIR` *(default `../stl-hackathon-2026-grid-starter`, resolved relative to repo root)*: External GRID starter archive path.
* `GRID_API_KEY` *(optional)*: Enables **Verify Live GRID Parity** against the live GRID Series State API.
* `HOST` / `PORT` *(defaults `127.0.0.1` / `8080`)*: Bind address and port for `iwilldraft-api`.
* `IWILLDRAFT_API_URL` *(optional, defaults to `http://${HOST}:${PORT}`)*: Upstream backend URL used by Next.js.
* `FRONTEND_PORT` *(default `3000`)*: Port for the Next.js dev server.
* `DEFAULT_EVENT_PREFIX` / `DEFAULT_YEAR` *(defaults `LCS - Split` / `2026`)*: Default ordered-draft cohort pre-warmed on startup.

</details>

### 4. Smoke Check
* **Pre-Match Series Prep:** `http://localhost:3000`
* **Example Bo5 Huddle (Cloud9 Kia vs. FlyQuest):** `http://localhost:3000/series/2953533`
* **Backend Health JSON:** `http://localhost:3000/api/health`

---

## User Guide

### 1. Series Setup & Fearless Lock Strip
Use the top bar (`SeriesHeader`) to configure the active matchup and ruleset context:
* **Our Team / Opponent:** Hydrates each team's most recent completed 5-player roster from GRID.
* **Fearless Game (`G1`–`G5`):** Sets the current series game (`0` to `40` cumulative locks) and adjusts historical last-20 pool coverage warnings.
* **Map Side (`Blue Side` / `Red Side`) & First Selection (`First Pick` / `Reply Pair`):** Kept strictly independent for Season 2026 rules, where Red map side frequently chooses First Pick.
* **Series Huddle / Replay:** Switch between the **Pre-Match Prep Sandbox** and any completed GRID series (`/series/[seriesId]`).
* **Fearless Lock & Ban State (`FearlessLockStrip`):**
  * **Fearless Locks** carry forward across Games `1–5` (synced automatically when viewing a series huddle, or manually editable in sandbox prep).
  * **Game Bans** apply to the current game only (bans never carry over in Hard Fearless).
  * **Take vs Starve** tracks tentative picks you simulate taking away before the next game.

### 2. Pool Cliffs & Take-vs-Starve Sandbox (`Pool Cliffs` tab)
* **Automatic Cliff Alerts:** Highlights any player who drops to **`<=1` stage-practiced option (`>=2` appearances in their leak-free last-20 games)** as a red Pool Cliff card. Players with `<5` recent stage games are tagged honestly as thin samples rather than triggering false cliffs.
* **Late-Series Coverage Warning:** In Games `4–5`, the header banner flags that historical last-20 pools cover under half of actual pro picks—reminding staff to prepare for pocket picks and scrim contingencies.
* **Take vs. Starve Simulation:** Click any open champion row on either roster to simulate locking it and immediately preview `After Sim: X -> Y practiced` cliff deltas.
* **Inspect GRID Evidence:** Click `n=<count>` next to any champion to open the **Evidence Drawer** showing every underlying game (`opponent`, `W/L`, `event`, `patch`, `date`) with a 1-click link into that series' huddle.

### 3. Conditional Opening Trees (`Opening Trees` tab)
* **2026 First Selection Split:** Shows how often the cohort (and the selected opponent) opens First Pick from Red Side vs. Blue Side.
* **Side & Order Filters:** Filter independently by **Responder Map Side** (`Any` / `Blue` / `Red`) and **First-Pick Drafter Map Side** (`Any` / `Blue` / `Red`).
* **Opener -> Reply Pairs:** Select any Phase-1 first-pick champion on the left to inspect:
  * **Observed Reply Pairs:** Exact 2-champion answers with opponent `n`, league `n`, live `Legal` / `Blocked (...)` status against active Fearless locks and bans, and **Inspect** buttons opening the Evidence Drawer.
  * **Empirical Opener-Conditioned Shortlist:** Legal reply candidates ranked by observed frequency shrunk toward league and team priors (explicitly empirical counts—never black-box win-probability autopilot).

### 4. Contingent Playbook Builder (`Playbook` tab)
* Click **+ New Branch** to author 2–3 coach-owned `If/Then` lines (`Map Side`, `Pick Order`, `Phase 1 Bans`, `Target 1st Pick Opener`, `Expected Opponent Reply Pair`, `Our B2/B3 or R1/R2 Response`, `Phase 2 Pinch Bans`, and `Macro & Tempo Note`).
* **Live Legality Validation:** Every edit is checked against active Fearless locks and current-game bans (`Legal`, `Warning` for wasted/duplicate bans on already-locked picks, or `Blocked` if a planned pick is unavailable).
* **Persistence & Portability:** Branches auto-save in browser `localStorage` and can be shared across staff via **Export JSON** / **Import JSON**.

### 5. 5-Minute Inter-Game Huddle (`/series/[seriesId]` -> `5-Min Huddle` tab)
Built for the tight locker-room turnaround between `Bo3`/`Bo5` games:
* **Game Progression Stepper (`After G1`..`After G5`):** Steps through the series and automatically syncs cumulative Fearless locks into the rest of the workspace.
* **Verify Live GRID Parity:** When `GRID_API_KEY` is configured, verifies 100% agreement between the live GRID Series State API and the local archive across all ordered `draftActions` and reconciled dragon counts.
* **Newly Triggered Pool Cliffs:** Surfaces exact `practicedBefore -> practicedAfter` drops (e.g., `APA: 2 -> 1 practiced after Twisted Fate locked`) with **+ Pin Cliff** to send them straight to the Stage Sheet.
* **Timestamped Early-Game VOD Windows:** Combines verified `GD@15`, reconciled first-dragon capture timestamps, and 2-minute post-dragon gold trajectories to flag specific collapse windows (e.g., `10:16–14:58`) for immediate review and **+ Pin to Stage Sheet**.

### 6. Riot-Compliant Printable Stage Sheet (`Stage Sheet` tab & Header Button)
* Select your active contingent branch, review any **Blocked Branch Warning** before printing, and optionally toggle **Include Stage Scratch Box** for live handwritten notes during the 30-second draft clock (where stage electronics are prohibited).
* Click **Print Stage Sheet (1-Page Letter)** (or **Print Stage Sheet** in the top header) to print a high-contrast, monochrome US Letter sheet containing the Fearless lock grid (`0–40`), current-game bans, selected `If/Then` line, opponent cliff triggers, and pinned huddle notes.

---

## Troubleshooting

* **Go Analytics Backend Offline banner on `/`:** Run `./scripts/env.sh --check` to verify `STL_DATA_DIR`, then start the full stack with `./scripts/dev.sh` (or backend only with `./scripts/backend.sh`).
* **Archive streaming errors (`zstd`):** Verify `zstd` is installed and available on `PATH` (`which zstd`).
* **`Verify Live GRID Parity` button disabled:** Set `GRID_API_KEY` in `.env` (or your shell) and restart `./scripts/dev.sh` / `./scripts/backend.sh`; archive-only mode continues working without an API key.

---

## Repository Layout

* `app/`: Next.js App Router pages (`/`, `/series/[seriesId]`) and `/api/[...path]` reverse proxy to the Go backend.
* `components/`: Coaching workspace modules (`SeriesHeader`, `FearlessLockStrip`, `PoolCliffBoard`, `OpeningTreeExplorer`, `PlaybookBuilder`, `HuddleDiffPanel`, `StageSheetPrintView`, `EvidenceDrawer`).
* `lib/`: Shared TypeScript domain contracts, API client, playbook store/Stage Sheet builder, and formatters (`lib/*.test.ts`).
* `backend/`: Go 1.25 analytics & GRID API service (`cmd/iwilldraft-api`, `internal/griddata`, `internal/fearless`, `internal/huddle`, `internal/api`).
* `scripts/`: Environment loader (`env.sh`), one-command bootstrap (`setup.sh`), backend launcher (`backend.sh`), and full-stack dev runner (`dev.sh`).
* `experiments/` & `prototypes/`: Preserved exploratory research and backtests.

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
