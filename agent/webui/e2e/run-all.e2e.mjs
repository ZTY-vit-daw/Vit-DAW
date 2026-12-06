/*
 * E2E-WEBUI-SCENARIO-2（池序 446）：test:e2e 聚合入口——顺序跑全部场景，聚合退出码。
 *
 * 纪律（卡面）：任一场景失败=非零退出；不得弱化或删改场景 1 既有断言（场景文件
 * 只增不改）。场景间串行：mock agent 端口（7878，可 E2E_MOCK_PORT）与 vite dev
 * 互斥，串行天然隔离，无并行端口争用。
 *
 * 新增场景：在 SCENARIOS 登记一行（文件名相对本目录）。
 */

import { spawnSync } from "node:child_process";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const E2E_ROOT = dirname(fileURLToPath(import.meta.url));
const SCENARIOS = ["tutor-journey.e2e.mjs", "project-journey.e2e.mjs", "beatpad-journey.e2e.mjs", "score-meter-journey.e2e.mjs", "score-pickup-journey.e2e.mjs", "score-highlight-journey.e2e.mjs", "material-audition-journey.e2e.mjs", "lesson-journey.e2e.mjs", "lesson-entry-design-binding.e2e.mjs", "ui-state-practice.e2e.mjs"];

const results = [];
for (const scenario of SCENARIOS) {
  const startedAt = Date.now();
  const proc = spawnSync(process.execPath, [resolve(E2E_ROOT, scenario)], {
    stdio: "inherit",
    env: process.env
  });
  const code = proc.status ?? (proc.error ? 1 : 0);
  const ms = Date.now() - startedAt;
  results.push({ scenario, code, ms });
  console.log(`[run-all] ${scenario} -> exit ${code} (${ms}ms)`);
}

const failed = results.filter((entry) => entry.code !== 0);
const summary =
  `[run-all] 场景 ${results.length} 个：PASS ${results.length - failed.length} / FAIL ${failed.length}` +
  (failed.length > 0 ? `（失败：${failed.map((entry) => `${entry.scenario}=exit ${entry.code}`).join("、")}）` : "");
console.log(summary);
process.exit(failed.length > 0 ? 1 : 0);
