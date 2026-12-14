import test from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { resolveReleasePlan } from "./resolve-release.mjs";
import { detectCiChanges } from "./detect-ci-changes.mjs";

function createRepo() {
  const dir = mkdtempSync(join(tmpdir(), "airvoice-release-test-"));
  const run = (...args) =>
    execFileSync("git", args, {
      cwd: dir,
      encoding: "utf8",
      env: {
        ...process.env,
        GIT_AUTHOR_NAME: "Test",
        GIT_AUTHOR_EMAIL: "test@example.com",
        GIT_COMMITTER_NAME: "Test",
        GIT_COMMITTER_EMAIL: "test@example.com",
      },
    }).trim();

  run("init", "-b", "main");

  const commitFile = (relPath, content, message) => {
    const full = join(dir, relPath);
    mkdirSync(dirname(full), { recursive: true });
    writeFileSync(full, content);
    run("add", relPath);
    run("commit", "-m", message);
    return run("rev-parse", "HEAD");
  };

  return {
    dir,
    run,
    commitFile,
    cleanup: () => rmSync(dir, { recursive: true, force: true }),
  };
}

test("auto release bumps patch on app change and skips iOS when ios/ untouched", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "package main\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cli/main.go", "package main // fix\n", "🐛 [cli]: Fix bug");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "0.4.6");
    assert.equal(plan.tag, "v0.4.6");
    assert.equal(plan.createTag, true);
    assert.equal(plan.iosChanged, false);
    assert.equal(plan.appChanged, true);
    assert.equal(plan.bump, "patch");
  } finally {
    repo.cleanup();
  }
});

test("auto release sets iosChanged=true when ios/ changes", () => {
  const repo = createRepo();
  try {
    repo.commitFile("ios/App.swift", "// v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("ios/App.swift", "// v2\n", "✨ [ios]: Improve mic button");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "0.4.6");
    assert.equal(plan.iosChanged, true);
    assert.equal(plan.appChanged, false);
  } finally {
    repo.cleanup();
  }
});

test("auto release skips docs and website-only commits", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "package main\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("README.md", "# Airvoice\n", "📝 Update README");
    repo.commitFile("website/src/index.astro", "<div/>\n", "🎨 Update website");
    repo.commitFile("docs/notes.md", "# notes\n", "📝 Add docs note");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
    });
    assert.equal(plan.skip, true);
  } finally {
    repo.cleanup();
  }
});

test("auto release honors [major] > [minor] > patch across range and ignores [skip release]", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cli/main.go", "v2\n", "✨ [cli]: New feature [minor]");
    repo.commitFile("desktop/app.go", "v2\n", "💥 [desktop]: Breaking change [major]");
    repo.commitFile("README.md", "docs\n", "📝 Update docs");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "1.0.0");
    assert.equal(plan.bump, "major");

    // HEAD with [skip release] skips even when unreleased code exists
    repo.commitFile("cli/main.go", "v3\n", "🔧 Chore [skip release]");
    const skipped = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
    });
    assert.equal(skipped.skip, true);
  } finally {
    repo.cleanup();
  }
});

test("auto release skips stale commit that is an ancestor of highest tag", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    const c1 = repo.commitFile("desktop/app.go", "v2\n", "fix desktop");
    repo.commitFile("cli/main.go", "v2\n", "fix cli");
    repo.run("tag", "v0.4.6");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "branch",
      refName: "main",
      targetSha: c1,
    });
    assert.equal(plan.skip, true);
    assert.match(plan.reason, /ancestor of v0\.4\.6/);
  } finally {
    repo.cleanup();
  }
});

test("manual workflow_dispatch supports minor, explicit version, and ios modes", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");

    const minorPlan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "workflow_dispatch",
      inputBump: "minor",
      inputIos: "always",
    });
    assert.equal(minorPlan.skip, false);
    assert.equal(minorPlan.version, "0.5.0");
    assert.equal(minorPlan.iosChanged, true);

    const explicitPlan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "workflow_dispatch",
      inputVersion: "2.0.0",
      inputIos: "skip",
    });
    assert.equal(explicitPlan.skip, false);
    assert.equal(explicitPlan.version, "2.0.0");
    assert.equal(explicitPlan.iosChanged, false);
  } finally {
    repo.cleanup();
  }
});

test("manual tag push reuses existing tag without re-creating it", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.5.0");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      eventName: "push",
      refType: "tag",
      refName: "v0.5.0",
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "0.5.0");
    assert.equal(plan.tag, "v0.5.0");
    assert.equal(plan.createTag, false);
    assert.equal(plan.iosChanged, true);
  } finally {
    repo.cleanup();
  }
});

test("detectCiChanges checks all unreleased commits since latest tag on push to main", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("desktop/app.go", "v2\n", "desktop change");
    repo.commitFile("cli/main.go", "v2\n", "cli change");

    const scopes = detectCiChanges({ cwd: repo.dir, eventName: "push" });
    assert.equal(scopes.cli, true);
    assert.equal(scopes.desktop, true);
    assert.equal(scopes.android, false);
    assert.equal(scopes.ios, false);
    assert.equal(scopes.website, false);
  } finally {
    repo.cleanup();
  }
});

test("detectCiChanges tests desktop when only shared cli/ code changes", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/server/s.go", "package server\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cli/server/s.go", "package server // v2\n", "cli server change");

    const scopes = detectCiChanges({ cwd: repo.dir, eventName: "push" });
    assert.equal(scopes.cli, true);
    assert.equal(scopes.desktop, true);
  } finally {
    repo.cleanup();
  }
});

test("detectCiChanges enables ios scope when ios/ files change", () => {
  const repo = createRepo();
  try {
    repo.commitFile("ios/Airvoice/Services/ConnectionManager.swift", "// v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("ios/Airvoice/Services/ConnectionManager.swift", "// v2\n", "update ios");

    const scopes = detectCiChanges({ cwd: repo.dir, eventName: "push" });
    assert.equal(scopes.cli, false);
    assert.equal(scopes.desktop, false);
    assert.equal(scopes.android, false);
    assert.equal(scopes.ios, true);
    assert.equal(scopes.website, false);
  } finally {
    repo.cleanup();
  }
});

test("detectCiChanges enables cli scope when relay/ or cmd/ files change", () => {
  const repo = createRepo();
  try {
    repo.commitFile("relay/server.go", "package relay\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cmd/airvoice-relay/main.go", "package main\n", "add relay cmd");

    const scopes = detectCiChanges({ cwd: repo.dir, eventName: "push" });
    assert.equal(scopes.cli, true);
    assert.equal(scopes.desktop, false);
    assert.equal(scopes.android, false);
    assert.equal(scopes.ios, false);
    assert.equal(scopes.website, false);
  } finally {
    repo.cleanup();
  }
});

const push = { eventName: "push", refType: "branch", refName: "main" };

test("pure iOS change plans a tag but no CLI/Desktop/Android rebuild", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("ios/App.swift", "// v2\n", "✨ [ios]: tweak");

    const plan = resolveReleasePlan({ cwd: repo.dir, ...push });
    assert.equal(plan.skip, false);
    assert.equal(plan.iosChanged, true);
    assert.equal(plan.appChanged, false);
  } finally {
    repo.cleanup();
  }
});

test("shared scripts count as app change even with iOS files", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("ios/App.swift", "// v2\n", "ios");
    repo.commitFile("scripts/lib.sh", "# v2\n", "lib");

    const plan = resolveReleasePlan({ cwd: repo.dir, ...push });
    assert.equal(plan.iosChanged, true);
    assert.equal(plan.appChanged, true);
  } finally {
    repo.cleanup();
  }
});

test("run behind origin/main tip is skipped even when no tag covers it", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    const old = repo.commitFile("cli/main.go", "v2\n", "fix cli");
    const tip = repo.commitFile("README.md", "docs\n", "docs");
    repo.run("update-ref", "refs/remotes/origin/main", tip);

    const stale = resolveReleasePlan({ cwd: repo.dir, ...push, targetSha: old });
    assert.equal(stale.skip, true);
    assert.match(stale.reason, /behind origin\/main/);

    const current = resolveReleasePlan({ cwd: repo.dir, ...push, targetSha: tip });
    assert.equal(current.skip, false);
  } finally {
    repo.cleanup();
  }
});

test("run behind a [skip release] tip is not stale", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    const release = repo.commitFile("cli/main.go", "v2\n", "fix cli");
    const tip = repo.commitFile("README.md", "bot\n", "🔧 bump formula [skip release]");
    repo.run("update-ref", "refs/remotes/origin/main", tip);

    const plan = resolveReleasePlan({ cwd: repo.dir, ...push, targetSha: release });
    assert.equal(plan.skip, false);
  } finally {
    repo.cleanup();
  }
});

test("unreleased pre-claimed tags burn a version but do not move the range base", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("desktop/app.go", "v2\n", "desktop change");
    repo.run("tag", "v0.4.6"); // claimed by a run that failed before publishing
    repo.commitFile("ios/App.swift", "// v2\n", "ios change");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      ...push,
      releasedTags: new Set(["v0.4.5"]),
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "0.4.7");
    assert.equal(plan.appChanged, true); // desktop change is still in range
  } finally {
    repo.cleanup();
  }
});

test("re-running a failed run whose tag has no Release is not treated as already tagged", () => {
  const repo = createRepo();
  try {
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cli/main.go", "v2\n", "fix cli");
    repo.run("tag", "v0.4.6");

    const plan = resolveReleasePlan({
      cwd: repo.dir,
      ...push,
      releasedTags: new Set(["v0.4.5"]),
    });
    assert.equal(plan.skip, false);
    assert.equal(plan.version, "0.4.7");
  } finally {
    repo.cleanup();
  }
});

test("claiming a tag bumps past one already taken on the remote", () => {
  const repo = createRepo();
  const remote = mkdtempSync(join(tmpdir(), "airvoice-remote-"));
  try {
    execFileSync("git", ["init", "--bare", "-b", "main", remote]);
    repo.commitFile("cli/main.go", "v1\n", "init");
    repo.run("tag", "v0.4.5");
    repo.commitFile("cli/main.go", "v2\n", "fix cli");
    repo.run("remote", "add", "origin", remote);
    repo.run("push", "origin", "main", "v0.4.5");

    // Another run claims v0.4.6 after our checkout but before our push.
    const other = repo.commitFile("cli/other.go", "x\n", "other");
    repo.run("push", "origin", `${other}:refs/tags/v0.4.6`);
    repo.run("reset", "--hard", "HEAD~1");

    const plan = resolveReleasePlan({ cwd: repo.dir, ...push, claim: true });
    assert.equal(plan.version, "0.4.7");
    assert.equal(plan.tag, "v0.4.7");
    assert.match(repo.run("ls-remote", "--tags", "origin", "v0.4.7"), /refs\/tags\/v0\.4\.7/);
  } finally {
    repo.cleanup();
    rmSync(remote, { recursive: true, force: true });
  }
});
