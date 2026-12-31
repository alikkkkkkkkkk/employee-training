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

async function publish(page: Page) {
  await page.getByRole("button", { name: "Опубликовать", exact: true }).click();
  await page.getByRole("button", { name: "Подтвердить публикацию" }).click();
  await expect(
    page.getByRole("heading", { name: "Курсы", exact: true }),
  ).toBeVisible();
}

export async function courseJourney(
  mentor: Page,
  learner: Page,
  email: string,
) {
  const title = "Деловая переписка";

  await test.step("Конструктор и назначение", async () => {
    await mentor
      .getByRole("link", { name: "Курсы", exact: true })
      .first()
      .click();
    await mentor.getByRole("link", { name: "Создать курс" }).click();
    await mentor.getByLabel("Название курса").fill(title);
    await mentor.getByRole("button", { name: "Добавить модуль" }).click();
    await mentor.getByLabel("Название модуля").fill("Первое письмо клиенту");
    await mentor.getByRole("button", { name: "Добавить урок" }).click();
    await mentor.getByLabel("Название урока").fill("Как выбрать тему письма");
    await mentor
      .getByLabel("Текст урока")
      .fill(
        "# Тема письма\nПомогите адресату понять цель письма.\n- Назовите проект\n- Укажите срок\n! Предложите **конкретное действие**.",
      );
    await inspect(mentor, "editor");
    await mentor.getByRole("button", { name: "Итоговый экзамен" }).click();
    await mentor.getByRole("button", { name: "Добавить вопрос" }).click();
    await mentor.getByLabel("Текст вопроса").fill("Какая тема понятнее?");
    await mentor
      .getByLabel("Вариант 1", { exact: true })
      .fill("Утвердите макет до пятницы");
    await mentor.getByLabel("Вариант 2", { exact: true }).fill("Срочно!");
    await mentor.getByLabel("Верный вариант 1").check();
    await publish(mentor);
    await mentor
      .getByRole("article")
      .filter({ hasText: title })
      .getByRole("link", { name: "Назначить" })
      .click();
    const dialog = mentor.getByRole("dialog");
    await dialog.getByRole("checkbox", { name: new RegExp(email) }).check();
    await dialog
      .getByRole("button", { name: "Назначить", exact: true })
      .click();
    await expect(dialog).toHaveCount(0);
    await expect(
      mentor.getByRole("row").filter({ hasText: title }),
    ).toContainText("v1");
  });
  await test.step("Прохождение и результат", async () => {
    await learner.reload();
    await learner
      .getByRole("link", { name: "Моё обучение", exact: true })
      .first()
      .click();
    await learner
      .getByRole("article")
      .filter({ hasText: title })
      .getByRole("link", { name: "Начать" })
      .click();
    await expect(learner.getByText("конкретное действие")).toBeVisible();
    await inspect(learner, "study");
    await learner.getByRole("button", { name: "Материал прочитан" }).click();
    await learner
      .getByRole("radio", { name: "Утвердите макет до пятницы" })
      .check();
    await learner.getByRole("button", { name: "Отправить ответы" }).click();
    await expect(learner.getByText("Курс завершён · 100%")).toBeVisible();
    await mentor.reload();
    await expect(
      mentor.getByRole("row").filter({ hasText: title }),
    ).toContainText("100%");
  });
  await test.step("Публикация второй версии", async () => {
    await mentor
      .getByRole("link", { name: "Курсы", exact: true })
      .first()
      .click();
    await mentor
      .getByRole("article")
      .filter({ hasText: title })
      .getByRole("link", { name: "Редактировать" })
      .click();
    await mentor.getByLabel("Название курса").fill(title + " для новичков");
    await publish(mentor);
    await expect(
      mentor.getByRole("article").filter({ hasText: title }),
    ).toContainText("v2");
    await learner.reload();
    await expect(
      learner.getByRole("heading", { name: title, exact: true }),
    ).toBeVisible();
    await expect(learner.getByText(/Версия 1 ·/)).toBeVisible();
    await expect(learner.getByText("Курс завершён · 100%")).toBeVisible();
    await mentor
      .getByRole("link", { name: "Назначения", exact: true })
      .first()
      .click();
    const prior = mentor.getByRole("row").filter({ hasText: title });
    await expect(prior).toContainText("v1");
    await expect(prior).toContainText("100%");
  });
}
