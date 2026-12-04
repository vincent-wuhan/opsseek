import { expect, test } from '@playwright/test';

test('ten skill detail layouts retain attributes, file browsing and permission states', async ({
  page
}) => {
  const errors: string[] = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await page.goto('preview/skill-row-detail-options-preview.html');
  await expect(page.locator('[data-option]')).toHaveCount(11);

  for (let index = 0; index < 10; index++) {
    await page.locator(`[data-option="${index}"]`).click();
    await expect(page.locator('#design-title')).toContainText(
      String(index + 1).padStart(2, '0')
    );
    await expect(page.locator('#expanded')).toBeVisible();
    await page.getByRole('button', { name: '全部属性', exact: true }).click();
    const dialog = page.getByRole('dialog');
    for (const label of [
      '技能名称 · metadata.display',
      '技能标识 · name',
      '技能版本 · metadata.version',
      '适用对象 · metadata.objects',
      '技能标签 · metadata.tags',
      '技能描述 · description',
      '许可类型 · license',
      '兼容说明 · compatibility',
      '允许工具 · allowed-tools',
      '平台管理信息',
      '版本信息'
    ])
      await expect(dialog).toContainText(label);
    await dialog.getByRole('button', { name: '关闭', exact: true }).click();

    if (index === 1) await page.locator('[data-tab="files"]').first().click();
    if (index === 8) await page.locator('[data-group="assets"]').click();
    const imageFile = page.locator('[data-file="assets/diagnostic-flow.svg"]');
    await imageFile.click();
    await expect(page.locator('.viewer img')).toBeVisible();
    await page.locator('[data-file="assets/report-template.bin"]').click();
    await expect(page.locator('.binary-view')).toContainText('二进制文件');
    await expect(page.locator('.binary-view')).toContainText('24.0 KiB');

    if (index === 8) await page.locator('[data-group="SKILL.md"]').click();
    await page.locator('[data-file="SKILL.md"]').click();
    await page.locator('[data-mode="source"]').click();
    await expect(page.locator('.viewer-body')).toContainText('allowed-tools:');
    await page.locator('[data-mode="preview"]').click();
    await expect(page.locator('.viewer-body h1')).toHaveText('Kafka故障诊断');

    await page.locator('[data-version]').selectOption('1');
    await expect(page.locator('[data-action="edit"]')).toBeDisabled();
    await expect(page.locator('.detail-bar')).toContainText('历史只读');
    await page.locator('[data-version]').selectOption('0');
    await expect(page.locator('[data-action="edit"]')).toBeEnabled();
    await page.getByLabel('权限视角').selectOption('builtin');
    await expect(page.locator('[data-action="edit"]')).toBeDisabled();
    await page.getByLabel('权限视角').selectOption('manager');
    await page.getByLabel('权限视角').selectOption('referenced');
    await expect(page.locator('[data-action="edit"]')).toBeDisabled();
    await expect(page.locator('#reference-count')).toHaveText('3');
    await page.getByLabel('权限视角').selectOption('manager');
    await page.getByRole('button', { name: '收起', exact: true }).click();
    await expect(page.locator('#expanded')).toBeHidden();
    await page
      .getByRole('button', { name: '展开技能详情', exact: true })
      .click();
    await expect(page.locator('#expanded')).toBeVisible();
  }
  expect(errors).toEqual([]);
});

test('all layouts fit desktop and mobile in both themes, including single-file packages', async ({
  page
}) => {
  await page.goto('preview/skill-row-detail-options-preview.html');
  for (const theme of ['light', 'dark']) {
    if (theme === 'dark')
      await page.getByRole('button', { name: '切换深色' }).click();
    for (const width of [1440, 960, 390]) {
      await page.setViewportSize({ width, height: 1000 });
      for (let index = 0; index < 10; index++) {
        await page.locator(`[data-option="${index}"]`).click();
        expect(
          await page.evaluate(
            () => document.documentElement.scrollWidth <= window.innerWidth
          ),
          `layout ${index + 1}, ${theme}, ${width}px`
        ).toBeTruthy();
        if (index === 1)
          await page.locator('[data-tab="files"]').first().click();
        await expect(page.locator('.viewer-body')).toBeVisible();
      }
    }
  }
  await page.getByLabel('技能包', { exact: true }).selectOption('single');
  for (let index = 0; index < 10; index++) {
    await page.locator(`[data-option="${index}"]`).click();
    if (index === 1) await page.locator('[data-tab="files"]').first().click();
    if (index === 8) await page.locator('[data-group="SKILL.md"]').click();
    await expect(page.locator('[data-file="SKILL.md"]')).toBeVisible();
    await expect(page.locator('.detail-footer')).toContainText('1 个文件');
  }
});
