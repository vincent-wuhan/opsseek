<script lang="ts">
  import { onMount } from 'svelte';
  import { Editor } from '@tiptap/core';
  import StarterKit from '@tiptap/starter-kit';
  import { Markdown } from '@tiptap/markdown';
  import { TableKit } from '@tiptap/extension-table';
  import TaskList from '@tiptap/extension-task-list';
  import TaskItem from '@tiptap/extension-task-item';
  import TextArea from './TextArea.svelte';

  export let value = '';
  export let rows = 10;
  export let ariaLabel = 'Markdown 编辑器';
  export let placeholder = '';
  export let disabled = false;
  export let required = false;
  let visual = false;
  let element: HTMLDivElement;
  let editor: Editor | undefined;
  let lastValue = '';
  // Preserve unsupported constructs verbatim instead of silently discarding them.
  $: sourceOnly = /!\[|<\/?[A-Za-z][^>]*>|<!--|^\[\^[^\]]+\]:/m.test(value);
  $: if (sourceOnly) visual = false;

  onMount(() => {
    editor = new Editor({
      element,
      extensions: [
        StarterKit,
        TableKit,
        TaskList,
        TaskItem.configure({ nested: true }),
        Markdown
      ],
      content: value,
      contentType: 'markdown',
      editable: !disabled,
      editorProps: {
        attributes: {
          role: 'textbox',
          'aria-label': `${ariaLabel}（所见即所得）`,
          'aria-multiline': 'true'
        }
      },
      onUpdate: ({ editor }) => {
        value = editor.getMarkdown();
        lastValue = value;
      }
    });
    lastValue = value;
    return () => editor?.destroy();
  });
  $: if (editor && value !== lastValue) {
    editor.commands.setContent(value, {
      contentType: 'markdown',
      emitUpdate: false
    });
    lastValue = value;
  }
  $: editor?.setEditable(!disabled, false);
</script>

<div class="markdown-editor">
  <div class="editor-toolbar" role="group" aria-label="编辑模式与格式">
    <button
      type="button"
      class="quiet-button"
      aria-pressed={!visual}
      on:click={() => (visual = false)}>Markdown</button
    >
    <button
      type="button"
      class="quiet-button"
      disabled={sourceOnly && !visual}
      aria-pressed={visual}
      on:click={() => (visual = true)}>所见即所得</button
    >
    {#if visual}
      <button
        type="button"
        class="quiet-button"
        {disabled}
        on:click={() =>
          editor?.chain().focus().toggleHeading({ level: 2 }).run()}
        >标题</button
      >
      <button
        type="button"
        class="quiet-button"
        {disabled}
        on:click={() => editor?.chain().focus().toggleBold().run()}>加粗</button
      >
      <button
        type="button"
        class="quiet-button"
        {disabled}
        on:click={() => editor?.chain().focus().toggleBulletList().run()}
        >列表</button
      >
      <button
        type="button"
        class="quiet-button"
        {disabled}
        on:click={() => editor?.chain().focus().toggleCodeBlock().run()}
        >代码块</button
      >
      <button
        type="button"
        class="quiet-button"
        {disabled}
        on:click={() =>
          editor
            ?.chain()
            .focus()
            .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
            .run()}>表格</button
      >
    {/if}
  </div>
  {#if sourceOnly && !visual}<small
      >内容含图片、脚注或原始 HTML，请使用 Markdown 模式编辑，以保留原始内容。</small
    >{/if}
  {#if !visual}<TextArea
      bind:value
      {rows}
      {ariaLabel}
      {placeholder}
      {disabled}
      {required}
    />{/if}
  <div class:hidden={!visual} class="visual-editor" bind:this={element}></div>
</div>

<style>
  .markdown-editor {
    min-width: 0;
    width: 100%;
  }
  .editor-toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-bottom: 6px;
  }
  .editor-toolbar button[aria-pressed='true'] {
    color: var(--theme-icon-fg);
    background: var(--theme-bg-subtle);
  }
  .visual-editor {
    border: 1px solid var(--theme-border-strong);
    border-radius: 4px;
    background: var(--theme-bg-input);
    color: var(--theme-fg);
  }
  .visual-editor:focus-within {
    border-color: var(--theme-border-focus);
  }
  .visual-editor :global(.tiptap) {
    min-height: 12rem;
    max-height: 32rem;
    overflow: auto;
    padding: 10px;
    outline: none;
    overflow-wrap: anywhere;
  }
  .visual-editor :global(pre) {
    padding: 8px;
    background: var(--theme-bg-subtle);
    white-space: pre-wrap;
  }
  .visual-editor :global(table) {
    border-collapse: collapse;
    width: 100%;
  }
  .visual-editor :global(td),
  .visual-editor :global(th) {
    border: 1px solid var(--theme-border-strong);
    padding: 6px;
  }
  .hidden {
    display: none;
  }
</style>
