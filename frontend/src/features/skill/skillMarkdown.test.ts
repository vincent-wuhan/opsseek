import { expect, it } from 'vitest';
import { renderSkillMarkdown } from './skillMarkdown';

it('renders Markdown and highlighted code without frontmatter in SKILL.md', () => {
  const html = renderSkillMarkdown(
    '---\nname: test\n---\n# 标题\n**重点**\n```go\nfunc main() {}\n```',
    true
  );
  expect(html).not.toContain('name: test');
  expect(html).toContain('<h1>标题</h1>');
  expect(html).toContain('<strong>重点</strong>');
  expect(html).toContain('hljs-keyword');
  expect(renderSkillMarkdown('---\n正文')).toContain('正文');
});

it('does not execute skill HTML, unsafe links, or load remote images', () => {
  const html = renderSkillMarkdown(
    '<script>alert(1)</script>\n\n[bad](javascript:alert) ![image](https://example.com/track.png)'
  );
  expect(html).not.toContain('<script>');
  expect(html).not.toContain('href="javascript:');
  expect(html).not.toContain('<img');
  expect(html).toContain('image');
});
