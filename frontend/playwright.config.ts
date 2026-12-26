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
  webServer: {
    command:
      'db=$(mktemp) && ../bin/employee-training -db "$db" -seed-platform && exec ../bin/employee-training -db "$db" -addr 127.0.0.1:18761 -static dist',
    url: baseURL + "/app/",
    reuseExistingServer: false,
    env: { OLLAMA_URL: "", OLLAMA_MODEL: "" },
  },
});
