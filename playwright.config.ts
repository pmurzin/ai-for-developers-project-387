import { defineConfig, devices } from "@playwright/test";

const port = 18080;
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: "list",
  outputDir: "test-results",
  use: {
    baseURL,
    trace: process.env.PLAYWRIGHT_TRACE === "on" ? "on" : "retain-on-failure",
    screenshot: process.env.PLAYWRIGHT_TRACE === "on" ? "on" : "only-on-failure",
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: {
    command: `npm run build -w web && go build -o bin/server ./cmd/server && PORT=${port} LOG_LEVEL=error ./bin/server`,
    url: `${baseURL}/healthz`,
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
