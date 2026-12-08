import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { fileURLToPath } from "node:url";

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(SCRIPTS_DIR, "..");

function makeTempDir(prefix: string): string {
  return fs.mkdtempSync(path.join(os.tmpdir(), prefix));
}

function createMinimalGridDataDir(dir: string): void {
  fs.mkdirSync(path.join(dir, "lol"), { recursive: true });
  fs.mkdirSync(path.join(dir, "meta"), { recursive: true });
  fs.writeFileSync(path.join(dir, "lol", "series.csv"), "series_id,event,stage,file\n");
  fs.writeFileSync(
    path.join(dir, "meta", "teams.csv"),
    "title,team_id,name,other_names,series_count,events,first_seen,last_seen\n",
  );
  fs.writeFileSync(
    path.join(dir, "meta", "characters.csv"),
    "title,character_id,name,games_played\n",
  );
  fs.writeFileSync(
    path.join(dir, "meta", "rosters.csv"),
    "title,series_id,session,game_id,team_id,team_name,side,player_id,player_name,character_id,character_name,participation_status\n",
  );
  fs.writeFileSync(
    path.join(dir, "meta", "games.csv"),
    "title,series_id,session,session_valid,game_id,game_number,patch,started_at,finished,winner_team_id\n",
  );
}

function cleanBaseEnv(overrides: Record<string, string | undefined> = {}): NodeJS.ProcessEnv {
  const env: NodeJS.ProcessEnv = { ...process.env };
  const managedKeys = [
    "IWILLDRAFT_ROOT",
    "IWILLDRAFT_ENV_FILE",
    "STL_DATA_DIR",
    "HOST",
    "PORT",
    "FRONTEND_PORT",
    "IWILLDRAFT_API_URL",
    "DEFAULT_EVENT_PREFIX",
    "DEFAULT_YEAR",
    ["GRID", "API", "KEY"].join("_"),
  ];
  for (const key of managedKeys) {
    delete env[key];
  }
  for (const [key, value] of Object.entries(overrides)) {
    if (value === undefined) {
      delete env[key];
    } else {
      env[key] = value;
    }
  }
  return env;
}

describe("env and startup scripts", () => {
  it("passes bash syntax validation for all scripts", () => {
    const scripts = ["env.sh", "setup.sh", "backend.sh", "dev.sh"].map((name) =>
      path.join(SCRIPTS_DIR, name),
    );
    const result = spawnSync("bash", ["-n", ...scripts], { encoding: "utf8" });
    assert.equal(result.status, 0, result.stderr);
  });

  it("loads .env safely, preserves shell precedence, resolves relative STL_DATA_DIR, and redacts keys", () => {
    const tmpBase = makeTempDir("iwilldraft-env-test-");
    try {
      const fakeRepo = path.join(tmpBase, "repo");
      const subDir = path.join(fakeRepo, "backend");
      const externalData = path.join(tmpBase, "grid-data");
      fs.mkdirSync(subDir, { recursive: true });
      createMinimalGridDataDir(externalData);

      const secretVar = ["GRID", "API", "KEY"].join("_");
      const secretValue = "example-redacted-token-value";
      const envFile = path.join(fakeRepo, ".env");
      fs.writeFileSync(
        envFile,
        [
          "# comment line",
          "STL_DATA_DIR=../grid-data\r",
          "PORT=8080",
          "export HOST='127.0.0.1'",
          "DEFAULT_EVENT_PREFIX=LCS - Split",
          'DEFAULT_YEAR="2026"',
          `${secretVar}=${secretValue}`,
          "",
        ].join("\n"),
      );

      // Source scripts/env.sh from inside a subdirectory and override PORT from shell
      const sourced = spawnSync(
        "bash",
        [
          "-euo",
          "pipefail",
          "-c",
          `source "${path.join(SCRIPTS_DIR, "env.sh")}"; printf '%s|%s|%s|%s|%s' "$STL_DATA_DIR" "$PORT" "$IWILLDRAFT_API_URL" "$DEFAULT_EVENT_PREFIX" "$DEFAULT_YEAR"`,
        ],
        {
          cwd: subDir,
          encoding: "utf8",
          env: cleanBaseEnv({
            IWILLDRAFT_ROOT: fakeRepo,
            IWILLDRAFT_ENV_FILE: envFile,
            PORT: "9091",
          }),
        },
      );

      assert.equal(sourced.status, 0, sourced.stderr);
      const expectedDataDir = fs.realpathSync(externalData);
      assert.equal(
        sourced.stdout,
        `${expectedDataDir}|9091|http://127.0.0.1:9091|LCS - Split|2026`,
      );

      // Verify --check passes and redacts secret
      const check = spawnSync("bash", [path.join(SCRIPTS_DIR, "env.sh"), "--check"], {
        cwd: fakeRepo,
        encoding: "utf8",
        env: cleanBaseEnv({
          IWILLDRAFT_ROOT: fakeRepo,
          IWILLDRAFT_ENV_FILE: envFile,
        }),
      });
      assert.equal(check.status, 0, check.stderr);
      assert.match(check.stdout, /Environment check passed\./);
      assert.match(check.stdout, /configured \(redacted\)/);
      assert.equal(check.stdout.includes(secretValue), false);
    } finally {
      fs.rmSync(tmpBase, { recursive: true, force: true });
    }
  });

  it("fails env.sh --check when GRID starter directory is missing or incomplete", () => {
    const tmpBase = makeTempDir("iwilldraft-env-missing-");
    try {
      const missingDir = path.join(tmpBase, "does-not-exist");
      const missing = spawnSync("bash", [path.join(SCRIPTS_DIR, "env.sh"), "--check"], {
        encoding: "utf8",
        env: cleanBaseEnv({
          IWILLDRAFT_ENV_FILE: path.join(tmpBase, "no.env"),
          STL_DATA_DIR: missingDir,
        }),
      });
      assert.notEqual(missing.status, 0);
      assert.match(missing.stderr, /GRID starter data directory not found/);

      const incompleteDir = path.join(tmpBase, "incomplete");
      fs.mkdirSync(path.join(incompleteDir, "lol"), { recursive: true });
      const incomplete = spawnSync("bash", [path.join(SCRIPTS_DIR, "env.sh"), "--check"], {
        encoding: "utf8",
        env: cleanBaseEnv({
          IWILLDRAFT_ENV_FILE: path.join(tmpBase, "no.env"),
          STL_DATA_DIR: incompleteDir,
        }),
      });
      assert.notEqual(incomplete.status, 0);
      assert.match(incomplete.stderr, /incomplete/);
      assert.match(incomplete.stderr, /lol\/series\.csv/);
    } finally {
      fs.rmSync(tmpBase, { recursive: true, force: true });
    }
  });

  it("bootstraps .env idempotently and blocks placing GRID data inside the repo", () => {
    const tmpBase = makeTempDir("iwilldraft-setup-test-");
    try {
      const fakeRepo = path.join(tmpBase, "repo");
      const externalData = path.join(tmpBase, "stl-hackathon-2026-grid-starter");
      fs.mkdirSync(fakeRepo, { recursive: true });
      fs.copyFileSync(path.join(REPO_ROOT, ".env.example"), path.join(fakeRepo, ".env.example"));
      createMinimalGridDataDir(externalData);

      // 1. Refuses data directory inside the repository
      const insideRepo = spawnSync(
        "bash",
        [
          path.join(SCRIPTS_DIR, "setup.sh"),
          "--data-dir",
          path.join(fakeRepo, "stl-hackathon-2026-grid-starter"),
          "--skip-install",
          "--skip-go",
        ],
        {
          cwd: fakeRepo,
          encoding: "utf8",
          env: cleanBaseEnv({ IWILLDRAFT_ROOT: fakeRepo }),
        },
      );
      assert.notEqual(insideRepo.status, 0);
      assert.match(insideRepo.stderr, /refusing to place licensed GRID data inside this repository/);

      // Rejected --data-dir should not have written a bad .env
      const envPath = path.join(fakeRepo, ".env");
      assert.equal(fs.existsSync(envPath), false);

      // 2. Creates .env and succeeds when external data already exists
      const ok = spawnSync(
        "bash",
        [path.join(SCRIPTS_DIR, "setup.sh"), "--skip-install", "--skip-go"],
        {
          cwd: fakeRepo,
          encoding: "utf8",
          env: cleanBaseEnv({ IWILLDRAFT_ROOT: fakeRepo }),
        },
      );
      assert.equal(ok.status, 0, ok.stderr);
      assert.equal(fs.existsSync(envPath), true);
      assert.match(ok.stdout, /GRID starter archive already ready/);
      assert.match(ok.stdout, /Setup complete!/);

      // 3. Keeps existing .env intact on subsequent runs
      fs.appendFileSync(envPath, "\n# custom-marker\n");
      const rerun = spawnSync(
        "bash",
        [path.join(SCRIPTS_DIR, "setup.sh"), "--skip-install", "--skip-go"],
        {
          cwd: fakeRepo,
          encoding: "utf8",
          env: cleanBaseEnv({ IWILLDRAFT_ROOT: fakeRepo }),
        },
      );
      assert.equal(rerun.status, 0, rerun.stderr);
      assert.match(rerun.stdout, /Keeping existing/);
      assert.match(fs.readFileSync(envPath, "utf8"), /# custom-marker/);
    } finally {
      fs.rmSync(tmpBase, { recursive: true, force: true });
    }
  });

  it("supports --help and fails fast on missing data dir in backend.sh and dev.sh", () => {
    const help = spawnSync("bash", [path.join(SCRIPTS_DIR, "dev.sh"), "--help"], {
      encoding: "utf8",
      env: cleanBaseEnv(),
    });
    assert.equal(help.status, 0, help.stderr);
    assert.match(help.stdout, /Usage: \.\/scripts\/dev\.sh/);

    const tmpBase = makeTempDir("iwilldraft-failfast-");
    try {
      const env = cleanBaseEnv({
        IWILLDRAFT_ENV_FILE: path.join(tmpBase, "no.env"),
        STL_DATA_DIR: path.join(tmpBase, "missing-data"),
      });

      const backend = spawnSync("bash", [path.join(SCRIPTS_DIR, "backend.sh")], {
        encoding: "utf8",
        env,
      });
      assert.notEqual(backend.status, 0);
      assert.match(backend.stderr, /GRID starter data directory not found/);

      const dev = spawnSync("bash", [path.join(SCRIPTS_DIR, "dev.sh")], {
        encoding: "utf8",
        env,
      });
      assert.notEqual(dev.status, 0);
      assert.match(dev.stderr, /GRID starter data directory not found/);
    } finally {
      fs.rmSync(tmpBase, { recursive: true, force: true });
    }
  });
});
