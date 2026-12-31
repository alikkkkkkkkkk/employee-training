import { defineConfig } from "@playwright/test";

const baseURL = "http://127.0.0.1:18761";
export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  timeout: 60000,
  use: {
    baseURL,
    launchOptions: { executablePath: process.env.CHROMIUM_PATH },
  },
  webServer: [
    {
      command: `db=$(mktemp) && trap 'rm -f -- "$db"' EXIT && make -C .. demo DB="$db" && make -C .. dev DB="$db" ADDR=127.0.0.1:18763 DEV_PORT=18764`,
      url: "http://127.0.0.1:18764/app/",
      reuseExistingServer: false,
      gracefulShutdown: { signal: "SIGINT", timeout: 5000 },
      env: { OLLAMA_URL: "", OLLAMA_MODEL: "" },
    },
    {
      command:
        'db=$(mktemp) && trap \'rm -f -- "$db"\' EXIT && ../bin/employee-training -db "$db" -seed-saas && ../bin/employee-training -db "$db" -seed-platform && ../bin/employee-training -db "$db" -addr 127.0.0.1:18761 -static dist',
      url: baseURL + "/app/",
      reuseExistingServer: false,
      gracefulShutdown: { signal: "SIGTERM", timeout: 5000 },
      env: { OLLAMA_URL: "", OLLAMA_MODEL: "" },
    },
    {
      command: `db=$(mktemp) && trap 'rm -f -- "$db"' EXIT && ../bin/employee-training -db "$db" -addr 127.0.0.1:18762 -static dist`,
      url: "http://127.0.0.1:18762/app/",
      reuseExistingServer: false,
      gracefulShutdown: { signal: "SIGTERM", timeout: 5000 },
      env: { OLLAMA_URL: "", OLLAMA_MODEL: "" },
    },
  ],
});
