import { readFileSync } from 'node:fs';
import { expect, test } from '@playwright/test';

const imports = [
  ...readFileSync('src/main.ts', 'utf8').matchAll(/import '(\.\/[^']+\.css)'/g)
]
  .map((m) => `import '/opsseek/src/${m[1].slice(2)}';`)
  .join('\n');
const documentText =
  '---\nname: custom-skill\ndescription: Inspect evidence.\n---\nUse [reference](references/tools.md).\n';
function version(id: string) {
  return {
    id,
    skill_id: id.startsWith('builtin') ? 'builtin' : 'custom',
    version: 1,
    status: 'published',
    origin: 'test.zip',
    created_at: '2026-01-01T00:00:00Z',
    content_sha256: 'a'.repeat(64),
    document: {
      frontmatter: {
        name: 'custom-skill',
        description: 'Inspect evidence.',
        fields: { name: 'custom-skill' }
      },
      body: 'Inspect evidence.',
      content_sha256: 'b'.repeat(64)
    },
    issues: [],
    files: [
      { path: 'SKILL.md', size: documentText.length, sha256: 'a'.repeat(64) },
      { path: 'assets/binary.dat', size: 2, sha256: 'b'.repeat(64) }
    ]
  };
}

test.beforeEach(async ({ page }) => {
  await page.route('**/skill-registry.html*', (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `<html><body><main id="fixture"></main><output id="notice"></output><script type="module">${imports}import '/opsseek/e2e/fixtures/skill-registry.ts';</script></body></html>`
    })
  );
  await page.route('**/api/v1/skills/*/versions', (route) => {
    const id = route.request().url().includes('/builtin/')
      ? 'builtin-v1'
      : 'custom-v1';
    return route.fulfill({ json: [version(id)] });
  });
  await page.route('**/api/v1/skill-versions/*', (route) =>
    route.fulfill({ json: version(route.request().url().split('/').pop()!) })
  );
  await page.route('**/api/v1/skill-versions/*/file?*', (route) =>
    route.fulfill({
      contentType: 'application/octet-stream',
      body: route.request().url().includes('SKILL.md')
        ? documentText
        : Buffer.from([0, 255])
    })
  );
  await page.route('**/api/v1/skills?*', (route) =>
    route.fulfill({ json: { items: [] } })
  );
  await page.goto('skill-registry.html');
});

test('built-in files remain readable and cannot be edited', async ({
  page
}) => {
  await page.getByRole('button', { name: '内置示例 builtin-skill' }).click();
  await expect(page.locator('.skill-file-preview')).toContainText(
    'Use [reference]'
  );
  await page.getByRole('button', { name: 'assets/binary.dat 2 B' }).click();
  await expect(
    page.getByText('二进制文件不直接预览，请导出技能包查看。')
  ).toBeVisible();
  await expect(page.getByRole('button', { name: '编辑新版本' })).toHaveCount(0);
  await expect(
    page.getByRole('button', { name: '删除技能', exact: true })
  ).toHaveCount(0);
  await expect(
    page.getByRole('button', { name: '复制', exact: true })
  ).toBeVisible();
  await page.goto('skill-registry.html?readonly');
  await expect(page.getByRole('button', { name: '导入技能' })).toHaveCount(0);
  await page.getByRole('button', { name: '自建示例 custom-skill' }).click();
  await expect(page.locator('.skill-file-preview')).toContainText(
    'Use [reference]'
  );
  await expect(page.getByRole('button', { name: '编辑新版本' })).toHaveCount(0);
});

test('editing creates a new draft and preserves original binary attachments', async ({
  page
}) => {
  await page.getByRole('button', { name: '自建示例 custom-skill' }).click();
  await page.getByRole('button', { name: '编辑新版本' }).click();
  await page
    .getByLabel('编辑 SKILL.md', { exact: true })
    .fill(documentText + 'Updated.');
  let saved: { files: { path: string; content: string }[] } | null = null;
  await page.route('**/api/v1/skills/custom/versions', async (route) => {
    saved = route.request().postDataJSON();
    return route.fulfill({
      json: { ...version('custom-v2'), version: 2, status: 'draft' }
    });
  });
  await page.getByRole('button', { name: '保存草稿' }).click();
  await expect(page.locator('#notice')).toContainText('已创建新草稿');
  expect(
    saved!.files.find((f) => f.path === 'assets/binary.dat')!.content
  ).toBe('AP8=');
  expect(
    Buffer.from(
      saved!.files.find((f) => f.path === 'SKILL.md')!.content,
      'base64'
    ).toString()
  ).toContain('Updated.');
});

test('preview selects only valid candidates and imports an explicit selection', async ({
  page
}) => {
  const valid = {
    root: 'one',
    document: version('custom-v1').document,
    files: [],
    issues: [],
    sha256: 'a'.repeat(64)
  };
  const invalid = {
    ...valid,
    root: 'two',
    issues: [
      {
        severity: 'error',
        path: 'SKILL.md',
        code: 'invalid_document',
        message: 'Missing description'
      }
    ]
  };
  await page.route('**/api/v1/skills/import/preview?*', (route) =>
    route.fulfill({ json: { items: [valid, invalid] } })
  );
  let importBody = '';
  await page.route('**/api/v1/skills/import?*', (route) => {
    importBody = route.request().postData() || '';
    return route.fulfill({ json: { items: [version('custom-v2')] } });
  });
  await page.getByRole('button', { name: '导入技能' }).click();
  await page.getByLabel('选择技能包').setInputFiles({
    name: 'SKILL.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from(documentText)
  });
  await page.getByRole('button', { name: '校验并预览' }).click();
  const dialog = page.getByRole('dialog');
  await expect(
    dialog.getByText('Missing description', { exact: false })
  ).toBeVisible();
  const checks = dialog.locator('tbody input[type=checkbox]');
  await expect(checks.nth(0)).toBeChecked();
  await expect(checks.nth(1)).toBeDisabled();
  await page.getByRole('button', { name: '确认导入' }).click();
  await expect(page.locator('#notice')).toContainText('技能已导入');
  expect(importBody).toContain('"root":"one"');
  expect(importBody).not.toContain('"root":"two"');
});

test('preview can be cancelled without creating a skill', async ({ page }) => {
  let imports = 0;
  await page.route('**/api/v1/skills/import/preview?*', async (route) => {
    await new Promise((r) => setTimeout(r, 500));
    await route.fulfill({ json: { items: [] } }).catch(() => {});
  });
  await page.route('**/api/v1/skills/import?*', (route) => {
    imports++;
    return route.fulfill({ json: { items: [] } });
  });
  await page.getByRole('button', { name: '新建技能' }).click();
  await page.getByRole('button', { name: '校验并预览' }).click();
  await page.getByRole('button', { name: '停止预览' }).click();
  await expect(page.getByRole('button', { name: '校验并预览' })).toBeEnabled();
  await page.getByRole('button', { name: '取消', exact: true }).click();
  expect(imports).toBe(0);
});

test('failed import keeps selections and reports the error inside its dialog', async ({
  page
}) => {
  const candidate = {
    root: '.',
    document: version('custom-v1').document,
    files: [],
    issues: [],
    sha256: 'a'.repeat(64)
  };
  await page.route('**/api/v1/skills/import/preview?*', (route) =>
    route.fulfill({ json: { items: [candidate] } })
  );
  await page.route('**/api/v1/skills/import?*', (route) =>
    route.fulfill({
      status: 409,
      json: {
        error: {
          code: 'conflict',
          message: '标识已存在，请选择新增版本或更换标识。'
        }
      }
    })
  );
  await page.getByRole('button', { name: '新建技能' }).click();
  await page.getByRole('button', { name: '校验并预览' }).click();
  await page.getByRole('button', { name: '确认导入' }).click();
  await expect(
    page.getByRole('dialog').getByText('标识已存在，请选择新增版本或更换标识。')
  ).toBeVisible();
  await expect(
    page.getByRole('dialog').locator('tbody input[type=checkbox]')
  ).toBeChecked();
  await expect(page.locator('#notice')).toBeEmpty();
});

test('skill list retains shared row states in both themes and fits a narrow viewport', async ({
  page
}) => {
  for (const [theme, color] of [
    ['light', 'rgb(255, 249, 244)'],
    ['dark', 'rgb(42, 41, 38)']
  ]) {
    await page.evaluate(
      (theme) => (document.documentElement.dataset.theme = theme),
      theme
    );
    await page.getByRole('button', { name: '内置示例 builtin-skill' }).click();
    await expect(page.locator('tr.selected td').first()).toHaveCSS(
      'background-color',
      color
    );
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(
    page.getByRole('complementary', { name: '技能详情' })
  ).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth
    )
  ).toBe(true);
});
