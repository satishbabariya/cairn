import { defineConfig, devices } from '@playwright/test';
import { execSync } from 'node:child_process';
import { mkdirSync, writeFileSync, rmSync, existsSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const PORT = 18181;
const ROOT = resolve(dirname(fileURLToPath(import.meta.url)));
const TMP = join(ROOT, '.tmp-data');
const REPO_SRC = join(TMP, 'fixture-src');
const REPO_BARE = join(TMP, 'fixture.git');
const CONFIG = join(TMP, 'cairn.toml');

function buildFixture() {
  rmSync(TMP, { recursive: true, force: true });
  mkdirSync(REPO_SRC, { recursive: true });
  const sh = (cmd: string, cwd = REPO_SRC) => execSync(cmd, { cwd, stdio: 'pipe' });
  sh('git init -b main');
  sh('git config user.email "e2e@cairn.invalid"');
  sh('git config user.name "Cairn E2E"');
  writeFileSync(join(REPO_SRC, 'README.md'), '# fixture\n\nE2E fixture for cairn.\n');
  mkdirSync(join(REPO_SRC, 'src'), { recursive: true });
  writeFileSync(join(REPO_SRC, 'src/main.go'), 'package main\n\nfunc main() {}\n');
  sh('git add .');
  sh('git commit -m "initial commit"');
  writeFileSync(join(REPO_SRC, 'src/main.go'), 'package main\n\nfunc main() { /* updated */ }\n');
  sh('git commit -am "second commit"');

  writeFileSync(
    join(REPO_SRC, 'GUIDE.md'),
    [
      '# Guide',
      '',
      'See the [intro](./README.md) for context.',
      '',
      '> [!NOTE]',
      '> This is a note.',
      '',
      '```go',
      'package main',
      '',
      'func main() {}',
      '```',
      '',
      'Inline math: $a + b$ here.',
      '',
      '$$',
      'E = mc^2',
      '$$',
      '',
      '```mermaid',
      'graph TD',
      '  A --> B',
      '```',
      '',
    ].join('\n'),
  );
  sh('git add . && git commit -m "add GUIDE.md"');
  sh(`git clone --bare ${REPO_SRC} ${REPO_BARE}`, ROOT);

  writeFileSync(
    CONFIG,
    [
      'mode = "personal"',
      `data_dir = "${TMP.replace(/\\/g, '/')}/data"`,
      '',
      '[[manual_repos]]',
      'npub = "npub1abc"',
      'name = "fixture"',
      `path = "${REPO_BARE.replace(/\\/g, '/')}"`,
      '',
    ].join('\n'),
  );
}

if (!existsSync(REPO_BARE)) {
  buildFixture();
}

export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: `http://127.0.0.1:${PORT}`,
    trace: 'retain-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: `../cairn --config ${CONFIG} --listen :${PORT}`,
    url: `http://127.0.0.1:${PORT}/+health/ready`,
    reuseExistingServer: !process.env.CI,
    timeout: 30_000,
  },
});
