import { expect, mailLink, signUp, test, workspace } from "./fixtures";

const base = `/w/${workspace.slug}`;

test("invite someone, who signs up from the email and joins", async ({ page, browser }) => {
  await page.goto(`${base}/members`);
  await page.getByLabel("Email").fill("bo@example.com");
  await page.getByLabel("Role", { exact: true }).selectOption("member");
  await page.getByRole("button", { name: "Send invitation" }).click();
  await expect(page.getByText("Invitation sent to bo@example.com.")).toBeVisible();
  await expect(page.getByText("Waiting to accept")).toBeVisible();

  const link = await mailLink(page, "bo@example.com", "invited");
  const bo = await browser.newContext({ storageState: { cookies: [], origins: [] } });
  const p = await bo.newPage();
  await p.goto(link);
  await expect(p.getByRole("heading", { name: `Join ${workspace.name}` })).toBeVisible();
  await p.getByRole("link", { name: "Create an account" }).click();
  await expect(p.getByLabel("Email")).toHaveValue("bo@example.com");
  await signUp(p, "Bo", "bo@example.com", "bo password 12");
  await p.getByRole("button", { name: "Join workspace" }).click();
  await expect(p).toHaveURL(new RegExp(`${base}$`));
  // A member doesn't see Settings.
  await expect(p.getByRole("link", { name: "Settings" })).toHaveCount(0);
  await bo.close();

  await page.goto(`${base}/members`);
  const row = page.locator('tr[data-member="bo@example.com"]');
  await expect(row).toBeVisible();
  // The select shows the new value at once; wait for the save before reloading.
  const saved = page.waitForResponse(
    (r) => r.request().method() === "POST" && r.url().endsWith("/role"),
  );
  await row.getByLabel("Role of Bo").selectOption("viewer");
  expect((await saved).ok()).toBe(true);
  await page.reload();
  await expect(
    page.locator('tr[data-member="bo@example.com"]').getByLabel("Role of Bo"),
  ).toHaveValue("viewer");
});
