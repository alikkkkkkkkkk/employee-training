import { courseJourney } from "./journey";
import { test, expect, type Page } from "@playwright/test";

async function inspect(page: Page, name: string) {
  for (const [width, height] of [
    [1440, 900],
    [1280, 720],
    [768, 1024],
    [390, 844],
  ]) {
    await page.setViewportSize({ width, height });
    await page.evaluate(() => document.fonts.ready);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
      name + " at " + width,
    ).toBeLessThanOrEqual(width);
    if (process.env.SCREENSHOT_DIR)
      await page.screenshot({
        path:
          process.env.SCREENSHOT_DIR + "/saas-" + name + "-" + width + ".png",
        fullPage: true,
        animations: "disabled",
      });
  }
  await page.setViewportSize({ width: 1440, height: 900 });
}
async function register(page: Page, email: string, name: string) {
  await page.getByRole("button", { name: "Создать аккаунт" }).click();
  await page.getByLabel("Имя и фамилия").fill(name);
  await page.getByLabel("Электронная почта").fill(email);
  await page.getByLabel("Пароль", { exact: true }).fill("Welcome-test-123");
  await page.getByRole("button", { name: "Зарегистрироваться" }).click();
}
test("Регистрация, компания, отдел и приглашение", async ({
  page,
  browser,
}) => {
  await page.goto("http://127.0.0.1:18762/app/");
  await register(page, "boss@academy.test", "Анна Смирнова");
  await page.getByLabel("Название организации").fill("Академия");
  await page.getByRole("button", { name: "Создать организацию" }).click();
  await expect(page.getByRole("heading", { name: "Академия" })).toBeVisible();
  const nav = page.getByRole("navigation", { name: "Разделы" });
  await nav.getByText("Отделы").click();
  await page.getByRole("button", { name: "Создать отдел" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Название отдела").fill("Исследования");
  await dialog.getByRole("button", { name: "Сохранить" }).click();
  await expect(dialog).toHaveCount(0);
  await nav.getByText("Сотрудники").click();
  await page.getByRole("button", { name: "Пригласить сотрудника" }).click();
  await dialog.getByLabel("Электронная почта").fill("student@academy.test");
  await dialog
    .getByRole("combobox", { name: "Отдел", exact: true })
    .selectOption({ label: "Исследования" });
  await dialog.getByRole("button", { name: "Создать ссылку" }).click();
  await expect(dialog.getByLabel("Ссылка-приглашение")).toHaveValue(/#invite=/);
  const employee = await browser.newPage();
  await employee.goto(
    await dialog.getByLabel("Ссылка-приглашение").inputValue(),
  );
  await register(employee, "student@academy.test", "Сергей Миронов");
  await employee.getByRole("button", { name: "Принять приглашение" }).click();
  await expect(
    employee.getByRole("heading", { name: "Моё обучение" }),
  ).toBeVisible();

  await page.reload();
  await expect(page.getByText("Сергей Миронов").first()).toBeVisible();
  await inspect(page, "employees");
  await courseJourney(page, employee, "student@academy.test");
  await employee.close();
});

test("Смена организации обновляет роль и очищает кабинет", async ({ page }) => {
  await page.goto("/app/");
  await page.getByLabel("Логин", { exact: true }).fill("admin@retail.test");
  await page.getByLabel("Пароль", { exact: true }).fill("Potok-demo-26");
  await page.getByRole("button", { name: "Войти" }).click();
  await expect(
    page.getByRole("heading", { name: "Розница · Север" }),
  ).toBeVisible();
  await inspect(page, "overview");
  await page
    .getByRole("combobox", { name: "Организация", exact: true })
    .selectOption({ label: "ИТ · Спектр" });
  await expect(
    page.getByRole("heading", { name: "Моё обучение" }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Сотрудники" })).toHaveCount(0);
  await expect(page.getByText("Приёмка товара", { exact: true })).toHaveCount(
    0,
  );
  await page
    .getByRole("combobox", { name: "Организация", exact: true })
    .selectOption({ label: "Розница · Север" });
  await expect(
    page.getByRole("heading", { name: "Розница · Север" }),
  ).toBeVisible();
});
