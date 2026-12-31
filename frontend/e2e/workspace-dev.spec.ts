import { expect, test as base, type Page } from "@playwright/test";

const test = base.extend({
  page: async ({ page }, runTest) => {
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    page.on("console", (message) => {
      if (message.type() === "error") errors.push(message.text());
    });
    await runTest(page);
    expect(errors, "Ошибки страницы и консоли").toEqual([]);
  },
});

test.use({ baseURL: "http://127.0.0.1:18764" });

const roles = {
  owner: "Владелец",
  admin: "Администратор",
  mentor: "Наставник",
  employee1: "Сотрудник",
};

async function signIn(page: Page, login: keyof typeof roles) {
  await page.getByLabel("Логин", { exact: true }).fill(login + "@retail.test");
  await page.getByLabel("Пароль", { exact: true }).fill("Potok-demo-26");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page.locator(".account small")).toHaveText(roles[login]);
  await expect(page.locator("main h1")).toHaveText(
    login === "employee1" ? "Моё обучение" : "Розница · Север",
  );
}

for (const login of Object.keys(roles) as (keyof typeof roles)[]) {
  test("dev: вход и навигация · " + login, async ({ page }) => {
    await page.goto("/app/");
    await expect(page.locator('script[src*="@vite/client"]')).toHaveCount(1);
    await signIn(page, login);
    const nav = page.getByRole("navigation", { name: "Разделы" });
    const sections =
      login === "employee1"
        ? ["Моё обучение"]
        : [
            "Курсы",
            "Сотрудники",
            ...(login === "mentor" ? [] : ["Отделы"]),
            "Назначения",
            "Аналитика",
          ];
    for (const label of [
      ...sections,
      "База знаний",
      "Уведомления",
      ...(login === "owner" ? ["Настройки"] : []),
      "Профиль",
    ]) {
      await nav.getByRole("link", { name: label }).click();
      await expect(page.locator("main h1")).toHaveText(
        label === "Настройки" ? "Настройки организации" : label,
      );
    }
    await page.reload();
    await expect(page.locator("main h1")).toHaveText("Профиль");
    if (login === "admin") {
      const org = page.getByRole("combobox", { name: "Организация" });
      await org.selectOption({ label: "ИТ · Спектр" });
      await expect(page.locator("main h1")).toHaveText("Моё обучение");
      await expect(nav.getByText("Сотрудники")).toHaveCount(0);
      await page.reload();
      await expect(page.locator(".account small")).toHaveText("Сотрудник");
      await org.selectOption({ label: "Розница · Север" });
      await expect(page.locator("main h1")).toHaveText("Розница · Север");
    }
    await page.getByRole("button", { name: "Выйти", exact: true }).click();
    await signIn(page, login);
  });
}

test("dev: scrollTo с Promise не становится очисткой эффекта", async ({
  page,
}) => {
  // Exercise the non-void browser API even on Chromium builds returning undefined.
  await page.addInitScript(() => {
    window.scrollTo = () => Promise.resolve();
  });
  await page.goto("/app/");
  await signIn(page, "owner");
  await page.getByRole("navigation").getByText("Курсы").click();
  await expect(page.locator("main h1")).toHaveText("Курсы");
});

// This test deliberately triggers a React diagnostic. Keep normal logins
// on the stricter fixture above, where any console error fails the test.
base("dev: восстановление после ошибки отображения", async ({ page }) => {
  const uncaught: string[] = [];
  page.on("pageerror", (error) => uncaught.push(error.message));
  await page.goto("http://127.0.0.1:18764/app/");
  await signIn(page, "owner");
  await page.evaluate(() => {
    window.scrollTo = () => {
      throw new Error("Intentional effect failure");
    };
  });
  await page.getByRole("navigation").getByText("Курсы").click();
  await expect(page.getByRole("alert")).toContainText(
    "Не удалось открыть кабинет",
  );
  await page.getByRole("button", { name: "Перезагрузить страницу" }).click();
  await expect(page.locator("main h1")).toHaveText("Курсы");
  expect(uncaught).toEqual([]);
});
