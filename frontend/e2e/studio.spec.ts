import { courseJourney } from "./journey";
import { test, expect, type Page } from "@playwright/test";

async function login(page: Page, login: string) {
  await page.goto("/app/");
  await page.getByLabel("Логин", { exact: true }).fill(login + "@retail.test");
  await page.getByLabel("Пароль", { exact: true }).fill("Potok-demo-26");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(
    page.getByRole("link", { name: "База знаний" }).first(),
  ).toBeVisible();
}

test("Наставник публикует и назначает курс, сотрудник сдаёт экзамен, версия 2 сохраняет историю", async ({
  page: mentor,
  browser,
}) => {
  const learner = await browser.newPage();
  await login(mentor, "mentor");
  await login(learner, "employee1");
  await courseJourney(mentor, learner, "employee1@retail.test");
  await learner.close();
});
