import { mount } from 'svelte';
import MarkdownEditor from '../../src/components/MarkdownEditor.svelte';

mount(MarkdownEditor, {
  target: document.querySelector('#fixture')!,
  props: {
    value: '```\nimport "fmt"\n```\n\n```python\nprint("keep")\n```'
  }
});
