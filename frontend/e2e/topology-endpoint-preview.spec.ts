import { expect, test } from '@playwright/test';

test('endpoint node proposals support themes, long addresses, multiple addresses and narrow screens', async ({
  page
}) => {
  const errors: string[] = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await page.goto('preview/topology-endpoint-options-preview.html');
  for (const theme of ['light', 'dark']) {
    if (theme === 'dark')
      await page.getByRole('button', { name: '切换深色' }).click();
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
    for (let option = 0; option < 4; option++) {
      await page.locator('[data-option="' + option + '"]').click();
      await expect(page.locator('#flow .node')).toHaveCount(4);
      await expect(page.locator('#samples .node')).toHaveCount(3);
      await expect(page.locator('#samples .node').last()).toContainText(
        '未发现端点'
      );
      const endpoint = page.locator('#flow .entity .address');
      await expect(endpoint).toHaveText(
        'https://payment-gateway.partner.example.com/api/v1'
      );
      const node = page.locator('#flow .entity');
      await node.focus();
      await expect(node.locator('.endpoint-detail')).toBeVisible();
    }
  }
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth
    )
  ).toBe(true);
  expect(errors).toEqual([]);
});
