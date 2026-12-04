import { expect, test } from '@playwright/test';

test('integrated skill detail preview retains timeline, version facts, package and traceability', async ({
  page
}) => {
  const errors: string[] = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await page.goto('preview/skill-row-detail-options-preview.html#option-11');
  await expect(page.locator('[data-option]')).toHaveCount(11);
  await expect(page.locator('#design-title')).toHaveText(
    '11 · 版本与包目录整合'
  );

  await expect(
    page.getByRole('button', { name: '查看较新的版本' })
  ).toBeVisible();
  await expect(
    page.getByRole('button', { name: '查看较早的版本' })
  ).toBeVisible();
  await expect(page.locator('[data-version-index]')).toHaveCount(4);
  await expect(page.locator('#integrated-attributes')).toContainText(
    '允许工具'
  );
  await expect(page.locator('.attribute-description')).toHaveAttribute(
    'title',
    /Kafka 集群/
  );
  await expect(page.locator('.attribute-fact.tools > span')).toHaveAttribute(
    'title',
    /repository_search/
  );
  await page.getByRole('button', { name: '全部属性', exact: true }).click();
  const properties = page.getByRole('dialog', { name: '版本完整属性' });
  await expect(properties).toContainText('发布者');
  await expect(properties).toContainText('版本说明');
  await properties.getByRole('button', { name: '关闭', exact: true }).click();

  await page.locator('[data-file="assets/report-template.bin"]').click();
  await expect(page.locator('#integrated-file-viewer')).toContainText(
    '二进制文件'
  );
  await page.locator('[data-version-index="1"]').click();
  await expect(page.locator('#row-version')).toHaveText('1.1.0');
  await expect(page.locator('#integrated-file-tree')).not.toContainText(
    'assets/'
  );
  await page.locator('[data-file="SKILL.md"]').click();
  await page.getByRole('button', { name: '源码', exact: true }).click();
  await expect(page.locator('#integrated-file-viewer')).toContainText(
    'allowed-tools:'
  );

  await page.locator('[data-option="8"]').click();
  await expect(page.locator('#design-title')).toContainText('09 · 包目录浏览');
  await page.locator('[data-option="10"]').click();
  await expect(page.locator('[data-version-index]')).toHaveCount(4);
  await page.getByLabel('技能包', { exact: true }).selectOption('single');
  await expect(page.locator('#integrated-file-tree [data-file]')).toHaveCount(
    1
  );
  await expect(page.locator('#integrated-file-tree')).toContainText(
    '技能包 · 1 个文件'
  );

  expect(errors).toEqual([]);
});

test('integrated preview remains responsive in both themes', async ({
  page
}) => {
  await page.goto('preview/skill-row-detail-options-preview.html#option-11');
  for (const theme of ['light', 'dark']) {
    if (theme === 'dark')
      await page.getByRole('button', { name: '切换深色', exact: true }).click();
    for (const width of [1440, 960, 390]) {
      await page.setViewportSize({ width, height: 1000 });
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= window.innerWidth
        )
      ).toBeTruthy();
      await expect(page.locator('#integrated-file-viewer')).toBeVisible();
      const node = page.locator('[data-version-index="0"]');
      await node.hover();
      await expect(node).toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
      await expect(page.locator('.integrated-preview .viewer-body')).toHaveCSS(
        'background-color',
        'rgba(0, 0, 0, 0)'
      );
    }
  }
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
});
