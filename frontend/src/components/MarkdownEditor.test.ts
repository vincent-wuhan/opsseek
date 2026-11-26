import { afterEach, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import MarkdownEditor from './MarkdownEditor.svelte';

let component: ReturnType<typeof mount>;
afterEach(async () => {
  if (component) await unmount(component);
  document.body.innerHTML = '';
});

it('keeps source intact when switching modes and preserves tables and code after visual edits', async () => {
  const source =
    '# 中文标题\n\n| 项目 | 状态 |\n| --- | --- |\n| 数据库 | 正常 |\n\n```sql\nSELECT count(*) FROM orders\n```\n\n- [x] 已检查';
  component = mount(MarkdownEditor, {
    target: document.body,
    props: { value: source }
  });
  flushSync();
  const click = (text: string) => {
    const button = [...document.querySelectorAll('button')].find(
      (b) => b.textContent === text
    )!;
    button.click();
    flushSync();
  };
  click('所见即所得');
  expect(document.querySelector('.tiptap table')?.textContent).toContain(
    '数据库'
  );
  expect(document.querySelector('.tiptap pre')?.textContent).toContain(
    'SELECT count(*)'
  );
  click('Markdown');
  expect(document.querySelector('textarea')!.value).toBe(source);
  click('所见即所得');
  const title = document.querySelector('.tiptap h1')!;
  title.textContent = '修改标题';
  // A real DOM edit is observed by ProseMirror and serialized back to Markdown.
  document
    .querySelector('.tiptap')!
    .dispatchEvent(new InputEvent('input', { bubbles: true }));
  await new Promise((resolve) => setTimeout(resolve, 20));
  flushSync();
  click('Markdown');
  const updated = document.querySelector('textarea')!.value;
  expect(updated).toContain('修改标题');
  expect(updated).toContain('数据库');
  expect(updated).toContain('```sql\nSELECT count(*) FROM orders');
});

it('retains unsupported Markdown in source mode instead of dropping it', () => {
  const source =
    '![证据][attachment]\n\n[attachment]: evidence.png\n\n<div>原始内容</div>';
  component = mount(MarkdownEditor, {
    target: document.body,
    props: { value: source }
  });
  flushSync();
  expect(
    [...document.querySelectorAll('button')].find(
      (button) => button.textContent === '所见即所得'
    )?.disabled
  ).toBe(true);
  expect(document.querySelector('textarea')!.value).toBe(source);
});
