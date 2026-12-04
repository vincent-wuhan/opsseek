import { Marked } from 'marked';
import hljs from 'highlight.js/lib/common';

function escape(text: string) {
  return text.replace(
    /[&<>"']/g,
    (char) =>
      ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#39;'
      })[char]!
  );
}

const parser = new Marked({
  gfm: true,
  renderer: {
    html: ({ text }) => escape(text),
    link({ href, tokens }) {
      const label = this.parser.parseInline(tokens);
      return /^(https?:|mailto:)/i.test(href)
        ? `<a href="${escape(href)}" target="_blank" rel="noreferrer">${label}</a>`
        : label;
    },
    // Package images are opened explicitly in the file viewer, not fetched remotely.
    image: ({ text }) => `<span>${escape(text)}</span>`,
    code({ text, lang }) {
      const language = (lang || '').trim().split(/\s+/)[0];
      const content = hljs.getLanguage(language)
        ? hljs.highlight(text, { language, ignoreIllegals: true }).value
        : escape(text);
      return `<pre><code>${content}</code></pre>`;
    }
  }
});

export function renderSkillMarkdown(source: string, root = false) {
  const body = root
    ? source.replace(/^---\r?\n[\s\S]*?\r?\n---(?:\r?\n|$)/, '')
    : source;
  return parser.parse(body, { async: false });
}
