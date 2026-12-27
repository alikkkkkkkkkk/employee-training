import { test, expect, type Page } from "@playwright/test";

async function login(page: Page, login: string) {
  await page.goto("/app/");
  await page.getByLabel("Логин", { exact: true }).fill(login);
  await page
    .getByLabel("Пароль", { exact: true })
    .fill(login === "mentor" ? "Mentor-demo-26" : "Employee-demo-26");
  await page.getByRole("button", { name: "Войти" }).click();
  await expect(
    page.getByRole("link", { name: "База знаний" }).first(),
  ).toBeVisible();
}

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
    if (process.env.SCREENSHOT_DIR && (width === 1440 || width === 390)) {
      await page.screenshot({
        path: process.env.SCREENSHOT_DIR + "/" + name + "-" + width + ".png",
        fullPage: true,
        animations: "disabled",
      });
    }
  }
  await page.setViewportSize({ width: 1440, height: 900 });
}

test("назначение, тест, отчёт наставника и источник в библиотеке", async ({
  page: mentor,
  browser,
}) => {
  await mentor.goto("/app/");
  await expect(mentor.getByText("Вход в кабинет")).toBeVisible();
  await inspect(mentor, "login");
  await login(mentor, "mentor");
  await expect(mentor.getByText("Иван Петров")).toBeVisible();
  await inspect(mentor, "mentor");
  await mentor.getByRole("button", { name: "Назначить курс" }).click();
  const dialog = mentor.getByRole("dialog");
  await dialog.getByLabel("Сотрудник").selectOption({ label: "Иван Петров" });
  await dialog.getByLabel("Курс").selectOption({ label: "Приёмка товара" });
  await dialog.getByRole("button", { name: "Назначить", exact: true }).click();
  await expect(dialog).toHaveCount(0);
  const employee = await browser.newPage();
  await login(employee, "employee");
  await employee.getByText("Продолжить обучение").click();
  await expect(employee.getByText("Материал прочитан")).toBeVisible();
  await inspect(employee, "lesson");
  await employee.getByLabel("Материал прочитан").check();
  await employee.getByText("Перейти к тесту").click();
  await expect(employee.locator("fieldset")).toHaveCount(5);
  await inspect(employee, "quiz");
  for (const [index, answer] of [1, 0, 2, 1, 1].entries()) {
    await employee
      .locator("fieldset")
      .nth(index)
      .getByRole("radio")
      .nth(answer)
      .check();
  }
  await employee.getByText("Отправить ответы").click();
  await expect(employee.getByText(/4 из 5/).first()).toBeVisible();
  await mentor.getByRole("link", { name: /Иван Петров/ }).click();
  await expect(mentor.getByText(/Пройдено модулей · 1 из 3/)).toBeVisible();
  await inspect(mentor, "profile");
  await mentor.getByText("База знаний", { exact: true }).first().click();
  await mentor.locator("input[type=file]").setInputFiles({
    name: "Памятка.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("Повреждённую упаковку поместите в зону проверки."),
  });
  await expect(mentor.getByText("Памятка.txt")).toBeVisible();
  await employee.goto("/app/knowledge");
  await employee.getByPlaceholder("Поиск по документам").fill("упаковку");
  await employee.getByText("Найти", { exact: true }).click();
  await expect(employee.getByText(/Памятка.txt · Строка 1/)).toBeVisible();
  await inspect(employee, "knowledge");
  await employee.getByRole("link", { name: /Памятка.txt · Строка 1/ }).click();
  await expect(
    employee.getByRole("heading", { name: "Памятка.txt" }),
  ).toBeVisible();
  await expect(employee.getByRole("button", { name: "Удалить" })).toHaveCount(
    0,
  );
  await employee.close();
});

test("несколько курсов и доступный экзамен", async ({ page }) => {
  await login(page, "employee2");
  await expect(page.getByText("Перейти к экзамену")).toBeVisible();
  await inspect(page, "employee");
  await page.goto("/app/courses/1");
  await expect(page.getByText("Перейти к экзамену")).toBeVisible();
  await inspect(page, "course");
  await page.getByText("Перейти к экзамену").click();
  await expect(page.locator("fieldset")).toHaveCount(10);
  await inspect(page, "exam");
  for (const [i, n] of [1, 0, 2, 1, 0, 2, 1, 0, 0, 0].entries()) {
    await page.locator("fieldset").nth(i).getByRole("radio").nth(n).check();
  }
  await page.getByText("Отправить ответы").click();
  await expect(
    page.getByText(/Курс завершён|Тест пройден/).first(),
  ).toBeVisible();
});
