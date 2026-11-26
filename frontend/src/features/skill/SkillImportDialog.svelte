<script lang="ts">
  import { onDestroy } from 'svelte';
  import {
    api,
    type SkillCatalogItem,
    type SkillPackage,
    type SkillVersion
  } from '../../lib/api';
  import type { ScopeChoice } from '../../lib/scope';
  import { errorMessage } from '../../lib/errorMessage';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import FileUpload from '../../components/FileUpload.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import ExpandableTable from '../../components/ExpandableTable.svelte';
  import SkillToolCatalog from './SkillToolCatalog.svelte';

  export let scopeId = '';
  export let scopes: ScopeChoice[] = [];
  export let create = false;
  export let onCancel: () => void;
  export let onImported: (
    versions: SkillVersion[],
    scope: string
  ) => void | Promise<void>;
  let targetScope = scopes.some((s) => s.id === scopeId)
    ? scopeId
    : (scopes[0]?.id ?? '');
  let file: File | null = null;
  let source =
    '---\nname: my-skill\ndescription: 描述此技能的用途，以及适合在什么任务中使用。\n---\n\n# 适用范围\n\n说明适合处理的对象和问题。\n\n# 对象关系\n\n说明调查时需要区分的对象与关系。\n\n# 工具指引\n\n说明可用工具的用途、参数来源和结果边界；具体 Schema 以运行时工具目录为准。\n\n# 诊断策略\n\n说明调查思路、诊断项与结论规范。\n\n# 巡检要则\n\n说明适合巡检的项目和报告要求。\n\n# 边界说明\n\n说明不可推断、不可执行或需要明确披露的限制。\n';
  let candidates: SkillPackage[] = [];
  let selected: string[] = [];
  let targets: Record<string, string> = {};
  let identifiers: Record<string, string> = {};
  let catalog: SkillCatalogItem[] = [];
  let message = '';
  let fieldError = '';
  let previewing = false;
  let importing = false;
  let controller: AbortController | null = null;
  let snapshot: File | null = null;
  const columns = [
    { key: 'name', label: '技能', width: '28%' },
    { key: 'report', label: '兼容性报告' },
    { key: 'target', label: '导入方式', width: '30%' }
  ];
  $: scopeOptions = scopes.map((s) => ({
    value: s.id,
    label: s.name,
    icon:
      s.type === 'platform'
        ? 'lucide:Building2'
        : s.type === 'team'
          ? 'lucide:Building'
          : 'lucide:FolderKanban'
  }));
  $: updateOptions = [
    { value: '', label: '新建技能' },
    ...catalog
      .filter((s) => s.scope_id === targetScope && s.source !== 'built-in')
      .map((s) => ({ value: s.id, label: `新增版本：${s.identifier}` }))
  ];

  function resetPreview() {
    controller?.abort();
    controller = null;
    previewing = false;
    candidates = [];
    selected = [];
    snapshot = null;
    message = '';
    fieldError = '';
  }
  function cancel() {
    resetPreview();
    onCancel();
  }
  onDestroy(() => controller?.abort());
  function formData() {
    const body = new FormData();
    if (snapshot) body.append('file', snapshot);
    return body;
  }
  async function preview() {
    resetPreview();
    if (!targetScope) {
      fieldError = '请选择有管理权限的范围。';
      return;
    }
    const upload = create
      ? new File([source], 'SKILL.md', { type: 'text/markdown' })
      : file;
    if (!upload || !upload.size) {
      fieldError = '请选择技能文件，或填写 SKILL.md。';
      return;
    }
    if (upload.size > 16 * 1024 * 1024) {
      fieldError = '上传文件不能超过 16 MiB。';
      return;
    }
    snapshot = upload;
    previewing = true;
    const abort = new AbortController();
    controller = abort;
    try {
      const [report, skills] = await Promise.all([
        api.previewSkillImport(targetScope, formData(), abort.signal),
        api.skills(targetScope)
      ]);
      if (abort.signal.aborted) return;
      candidates = report.items;
      catalog = skills.items;
      selected = candidates
        .filter((p) => !p.issues.some((i) => i.severity === 'error'))
        .map((p) => p.root);
      targets = {};
      identifiers = Object.fromEntries(
        candidates.map((p) => [p.root, p.document.frontmatter.name])
      );
    } catch (error) {
      if (!abort.signal.aborted)
        message = errorMessage(error, '技能包预览失败');
    } finally {
      if (controller === abort) {
        previewing = false;
        controller = null;
      }
    }
  }
  async function confirmImport() {
    if (importing || !snapshot || !selected.length) return;
    importing = true;
    message = '';
    try {
      const body = formData();
      body.append(
        'selections',
        JSON.stringify(
          selected.map((root) => ({
            root,
            skill_id: targets[root] || undefined,
            identifier: identifiers[root]
          }))
        )
      );
      const result = await api.importSkills(targetScope, body);
      await onImported(result.items, targetScope);
    } catch (error) {
      message = errorMessage(
        error,
        '导入失败，请检查标识是否重复及目标范围权限。'
      );
    } finally {
      importing = false;
    }
  }
</script>

<ModalDialog
  title={create ? '新建技能' : '导入技能'}
  size="wide"
  {message}
  busy={importing}
  busyLabel="正在导入…"
  confirmLabel={candidates.length ? '确认导入' : '校验并预览'}
  confirmDisabled={previewing || (candidates.length > 0 && !selected.length)}
  onCancel={cancel}
  onConfirm={candidates.length ? confirmImport : preview}
>
  <div slot="actions">
    {#if previewing}<button class="secondary" on:click={resetPreview}
        >停止预览</button
      >
    {:else if candidates.length}<button
        class="secondary"
        disabled={importing}
        on:click={resetPreview}>重新选择</button
      >{/if}
  </div>
  <div class="skill-import-form">
    <FormField label="目标范围" required asLabel={false}>
      <DropdownSelect
        options={scopeOptions}
        value={targetScope}
        ariaLabel="技能目标范围"
        showIcons
        iconTone="scope"
        disabled={previewing || importing || candidates.length > 0}
        on:change={(e) => {
          targetScope = String(e.detail);
          resetPreview();
        }}
      />
    </FormField>
    {#if !candidates.length}
      <FormField
        label={create ? 'SKILL.md' : '技能包'}
        required
        error={fieldError}
        asLabel={false}
      >
        {#if create}<div class="skill-create-layout">
            <div>
              <TextArea
                bind:value={source}
                rows={14}
                ariaLabel="SKILL.md 内容"
                placeholder="包含 name、description 的 YAML frontmatter 和 Markdown 指令"
                disabled={previewing}
                on:input={() => (fieldError = '')}
              />
            </div>
            <SkillToolCatalog />
          </div>
        {:else}<FileUpload
            bind:file
            accept=".md,.zip,.tar.gz,.tgz,.skill"
            ariaLabel="选择技能包"
            placeholder="SKILL.md / ZIP / tar.gz / .skill（ZIP）"
            disabled={previewing}
            on:change={() => (fieldError = '')}
          />{/if}
      </FormField>
      <p class="skill-hint">
        上传不超过 16 MiB，解压后不超过 64
        MiB。脚本仅保存、查看和导出，不执行或安装依赖。
      </p>
    {:else}
      <p class="skill-hint">
        已发现 {candidates.length} 个候选。选择要导入的技能；同名内容不会自动覆盖，须明确选择“新增版本”或使用新的平台标识。导入后为草稿。
      </p>
      <ExpandableTable
        {columns}
        rows={candidates}
        rowKey={(p) => p.root}
        selectable
        selectedIds={selected}
        canSelectRow={(p) =>
          !importing &&
          !p.issues.some((i: { severity: string }) => i.severity === 'error')}
        onSelectionChange={(ids) => (selected = ids)}
      >
        <svelte:fragment slot="cell" let:row let:column>
          {#if column.key === 'name'}<strong
              >{row.document.frontmatter.name || '无法解析'}</strong
            >
            <p class="skill-hint">{row.root}</p>
            <p>{row.document.frontmatter.description}</p>
          {:else if column.key === 'report'}
            {#if !row.issues.length}<span
                >标准格式校验通过；运行权限仍由平台控制。</span
              >{/if}
            {#each row.issues as issue}<p
                class:theme-status-danger={issue.severity === 'error'}
                class:theme-status-warning={issue.severity === 'warning'}
              >
                {issue.path}：{issue.message}
              </p>{/each}
            {#if row.document.frontmatter.compatibility}<p>
                环境要求：{row.document.frontmatter.compatibility}
              </p>{/if}
          {:else}
            <FormField label="导入方式" asLabel={false}
              ><DropdownSelect
                options={updateOptions}
                value={targets[row.root] || ''}
                ariaLabel={`导入方式 ${row.root}`}
                disabled={importing}
                on:change={(e) =>
                  (targets = { ...targets, [row.root]: String(e.detail) })}
              /></FormField
            >
            {#if !targets[row.root]}<FormField label="平台标识"
                ><TextInput
                  value={identifiers[row.root] || ''}
                  ariaLabel={`平台标识 ${row.root}`}
                  placeholder="例如：my-skill"
                  disabled={importing}
                  on:value={(e) =>
                    (identifiers = {
                      ...identifiers,
                      [row.root]: String(e.detail)
                    })}
                /></FormField
              >{/if}
          {/if}
        </svelte:fragment>
      </ExpandableTable>
    {/if}
    {#if previewing}<p role="status">正在读取并校验技能包…</p>{/if}
  </div>
</ModalDialog>
