<script lang="ts">
  import { onDestroy } from 'svelte';
  import {
    BookOpen,
    ChevronRight,
    Download,
    Copy,
    Pencil,
    Plus,
    RefreshCw,
    Trash2,
    Upload,
    X
  } from 'lucide-svelte';
  import { api, type SkillCatalogItem, type SkillVersion } from '../../lib/api';
  import { errorMessage } from '../../lib/errorMessage';
  import type { ScopeChoice } from '../../lib/scope';
  import SearchInput from '../../components/SearchInput.svelte';
  import ExpandableTable from '../../components/ExpandableTable.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import SkillImportDialog from './SkillImportDialog.svelte';
  export let skills: SkillCatalogItem[] = [];
  export let scopeId = '';
  export let scopeName: (id: string) => string;
  export let manageScopes: ScopeChoice[] = [];
  export let onReload: () => void | Promise<void> = () => {};
  export let onNotice: (message: string) => void;
  export let onError: (message: string) => void;
  let query = '';
  let category = 'all';
  let selectedSkillId = '';
  let selectedVersion: SkillVersion | null = null;
  let versions: SkillVersion[] = [];
  let loading = false;
  let detailError = '';
  let busy = false;
  let tab: 'files' | 'report' | 'versions' = 'files';
  let selectedPath = 'SKILL.md';
  let fileText = '';
  let binary = false;
  let fileLoading = false;
  let fileController: AbortController | null = null;
  let generation = 0;
  let uploadMode: '' | 'new' | 'import' = '';
  let lastScopeId = scopeId;
  let editing = false;
  let editorText = '';
  let editorError = '';
  let editorFiles: { path: string; content: string }[] = [];
  let dialog: '' | 'copy' | 'delete' | 'disable' = '';
  let dialogError = '';
  let copyScope = '';
  let copyIdentifier = '';
  const categories: Record<string, string> = {
    all: '全部',
    diagnosis: '诊断',
    monitoring: '监控',
    optimization: '优化',
    maintenance: '维护'
  };
  const columns = [
    { key: 'name', label: '名称', width: '30%' },
    { key: 'source', label: '来源', width: '90px' },
    { key: 'scope', label: '范围', width: '100px' },
    { key: 'description', label: '描述' },
    { key: 'actions', label: '操作', width: '64px' }
  ];
  $: filteredSkills = skills.filter(
    (s) =>
      (category === 'all' || s.category === category) &&
      `${s.name} ${s.identifier} ${s.description} ${s.tags.join(' ')}`
        .toLowerCase()
        .includes(query.trim().toLowerCase())
  );
  $: selectedSkill = skills.find((s) => s.id === selectedSkillId) ?? null;
  $: canEdit =
    !!selectedSkill &&
    selectedSkill.source !== 'built-in' &&
    manageScopes.some((s) => s.id === selectedSkill?.scope_id);
  $: scopeOptions = manageScopes.map((s) => ({
    value: s.id,
    label: s.name,
    icon:
      s.type === 'platform'
        ? 'lucide:Building2'
        : s.type === 'team'
          ? 'lucide:Building'
          : 'lucide:FolderKanban'
  }));
  $: if (selectedSkillId && !skills.some((s) => s.id === selectedSkillId))
    closeDetail();
  $: if (lastScopeId !== scopeId) {
    lastScopeId = scopeId;
    closeDetail();
    uploadMode = '';
  }
  onDestroy(() => {
    generation++;
    fileController?.abort();
  });
  function sourceLabel(source: string) {
    return source === 'built-in'
      ? '内置 · 只读'
      : source === 'imported'
        ? '导入'
        : '自建';
  }
  function statusLabel(status: string) {
    return status === 'published'
      ? '已发布'
      : status === 'disabled'
        ? '已停用'
        : '草稿';
  }
  function closeDetail() {
    generation++;
    fileController?.abort();
    selectedSkillId = '';
    selectedVersion = null;
    versions = [];
    editing = false;
    loading = false;
  }
  async function selectSkill(item: SkillCatalogItem) {
    const current = ++generation;
    fileController?.abort();
    selectedSkillId = item.id;
    selectedVersion = null;
    versions = [];
    loading = true;
    detailError = '';
    editing = false;
    try {
      const list = await api.skillVersions(item.id);
      if (current !== generation) return;
      versions = list;
      const id = list[0]?.id;
      if (id) await selectVersion(id, current);
    } catch (e) {
      if (current === generation)
        detailError = errorMessage(e, '技能版本加载失败');
    } finally {
      if (current === generation) loading = false;
    }
  }
  async function selectVersion(id: string, current = ++generation) {
    loading = true;
    detailError = '';
    fileController?.abort();
    try {
      const v = await api.skillVersion(id);
      if (current !== generation) return;
      selectedVersion = v;
      editing = false;
      await readFile('SKILL.md', v.id);
    } catch (e) {
      if (current === generation) detailError = errorMessage(e, '版本加载失败');
    } finally {
      if (current === generation) loading = false;
    }
  }
  async function readFile(path: string, versionId = selectedVersion?.id) {
    if (!versionId) return;
    fileController?.abort();
    const c = new AbortController();
    fileController = c;
    selectedPath = path;
    fileText = '';
    binary = false;
    fileLoading = true;
    detailError = '';
    try {
      const blob = await api.skillFile(versionId, path, c.signal);
      const bytes = new Uint8Array(await blob.arrayBuffer());
      if (c.signal.aborted) return;
      try {
        fileText = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
        binary = fileText.includes('\0');
      } catch {
        binary = true;
      }
    } catch (e) {
      if (!c.signal.aborted) detailError = errorMessage(e, '文件读取失败');
    } finally {
      if (fileController === c) fileLoading = false;
    }
  }
  function base64(bytes: Uint8Array) {
    let text = '';
    for (let i = 0; i < bytes.length; i += 8192)
      text += String.fromCharCode(...bytes.subarray(i, i + 8192));
    return btoa(text);
  }
  async function startEdit() {
    if (!canEdit || !selectedVersion) return;
    busy = true;
    editorError = '';
    const id = selectedVersion.id;
    try {
      const files = [];
      for (const file of selectedVersion.files) {
        const blob = await api.skillFile(id, file.path);
        const bytes = new Uint8Array(await blob.arrayBuffer());
        files.push({ path: file.path, content: base64(bytes) });
        if (file.path === 'SKILL.md')
          editorText = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
      }
      if (selectedVersion?.id === id) {
        editorFiles = files;
        editing = true;
      }
    } catch (e) {
      detailError = errorMessage(e, '读取编辑所需文件失败');
    } finally {
      busy = false;
    }
  }
  async function saveDraft() {
    if (!canEdit || busy) return;
    busy = true;
    editorError = '';
    try {
      const files = editorFiles.map((f) =>
        f.path === 'SKILL.md'
          ? { ...f, content: base64(new TextEncoder().encode(editorText)) }
          : f
      );
      const v = await api.createSkillVersion(selectedSkillId, { files });
      versions = [v, ...versions];
      editing = false;
      await selectVersion(v.id);
      onNotice('已创建新草稿，原版本与附件保持不变。');
    } catch (e) {
      editorError = errorMessage(e, '保存草稿失败');
    } finally {
      busy = false;
    }
  }
  async function publish() {
    if (!selectedVersion || !canEdit) return;
    busy = true;
    try {
      const v = await api.publishSkillVersion(
        selectedSkillId,
        selectedVersion.id
      );
      selectedVersion = v;
      versions = versions.map((x) => (x.id === v.id ? v : x));
      await onReload();
      onNotice('技能版本已发布');
    } catch (e) {
      detailError = errorMessage(e, '发布失败');
    } finally {
      busy = false;
    }
  }
  async function setDefault() {
    if (!selectedVersion || busy) return;
    busy = true;
    detailError = '';
    try {
      await api.setSkillDefault({
        scope_id: scopeId,
        skill_id: selectedSkillId,
        skill_version_id: selectedVersion.id
      });
      onNotice('当前范围默认技能已更新。');
    } catch (e) {
      detailError = errorMessage(e, '设置默认技能失败');
    } finally {
      busy = false;
    }
  }
  async function download() {
    if (!selectedVersion) return;
    busy = true;
    try {
      const blob = await api.exportSkill(selectedVersion.id);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = selectedVersion.document.frontmatter.name + '.zip';
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (e) {
      detailError = errorMessage(e, '导出失败');
    } finally {
      busy = false;
    }
  }
  function openDialog(kind: 'copy' | 'delete' | 'disable') {
    dialog = kind;
    dialogError = '';
    copyScope =
      manageScopes.find((s) => s.id === scopeId)?.id ??
      manageScopes[0]?.id ??
      '';
    copyIdentifier = (selectedSkill?.identifier || 'skill') + '-copy';
  }
  async function confirmDialog() {
    if (!selectedSkill || busy) return;
    busy = true;
    dialogError = '';
    try {
      if (dialog === 'copy' && selectedVersion) {
        await api.copySkill(selectedVersion.id, copyScope, copyIdentifier);
        onNotice('已复制为可编辑草稿。');
      } else if (dialog === 'delete') {
        await api.deleteSkill(selectedSkillId);
        closeDetail();
        onNotice('技能已删除，历史版本仍保留。');
      } else if (dialog === 'disable' && selectedVersion) {
        const v = await api.disableSkillVersion(
          selectedSkillId,
          selectedVersion.id
        );
        selectedVersion = v;
        versions = versions.map((x) => (x.id === v.id ? v : x));
        onNotice('技能版本已停用。');
      }
      dialog = '';
      await onReload();
    } catch (e) {
      dialogError = errorMessage(e, '操作失败');
    } finally {
      busy = false;
    }
  }
  async function imported(_versions: SkillVersion[], scope: string) {
    uploadMode = '';
    await onReload();
    onNotice(`技能已导入 ${scopeName(scope)}，发布后可使用。`);
  }
</script>

<section class="skill-page">
  <header class="skill-page-header">
    <div>
      <div class="skill-breadcrumb">
        <span>平台</span><ChevronRight size={13} /><strong>技能</strong>
      </div>
      <p>标准 SKILL.md · 可复用的诊断方法与参考资料</p>
    </div>
    <div class="skill-header-actions">
      <button
        class="secondary"
        on:click={async () => {
          try {
            await onReload();
          } catch (e) {
            onError(errorMessage(e, '刷新失败'));
          }
        }}><RefreshCw size={15} />刷新</button
      >
      {#if manageScopes.length}<button
          class="secondary"
          on:click={() => (uploadMode = 'import')}
          ><Upload size={15} />导入技能</button
        ><button class="primary" on:click={() => (uploadMode = 'new')}
          ><Plus size={16} />新建技能</button
        >{/if}
    </div>
  </header>
  <div class="skill-stat-grid">
    {#each [['技能总数', skills.length], ['内置只读', skills.filter((s) => s.source === 'built-in').length], ['已有发布版本', skills.filter((s) => s.default_version_id).length]] as stat}<article
        class="skill-stat-card"
      >
        <span>{stat[0]}</span><strong>{stat[1]}</strong>
      </article>{/each}
  </div>
  <div class="skill-filterbar">
    <SearchInput
      bind:value={query}
      placeholder="搜索名称、描述或标签"
      ariaLabel="搜索技能"
    />
    <div class="skill-category-filters">
      {#each Object.entries(categories) as [key, label]}<button
          class:active={category === key}
          on:click={() => (category = key)}>{label}</button
        >{/each}
    </div>
  </div>
  <div class="skill-content" class:has-detail={!!selectedSkill}>
    <section class="skill-list-panel panel">
      <ExpandableTable
        {columns}
        rows={filteredSkills}
        selectedIds={selectedSkillId ? [selectedSkillId] : []}
        onRowClick={(item) => !busy && selectSkill(item)}
        emptyText={skills.length
          ? '没有匹配的技能，请调整筛选条件。'
          : '尚无技能，可导入标准技能包或新建技能。'}
      >
        <svelte:fragment slot="cell" let:row let:column>
          {#if column.key === 'name'}<button
              class="skill-name-cell"
              disabled={busy}
              on:click|stopPropagation={() => selectSkill(row)}
              ><BookOpen size={17} class="skill-row-icon" /><span
                ><strong>{row.name}</strong><small>{row.identifier}</small
                ></span
              ></button
            >
          {:else if column.key === 'source'}{sourceLabel(row.source)}
          {:else if column.key === 'scope'}{scopeName(row.scope_id)}
          {:else if column.key === 'description'}<span class="skill-description"
              >{row.description}</span
            >
          {:else}<button
              class="icon-button"
              disabled={busy}
              aria-label={`查看 ${row.name}`}
              data-tooltip="查看技能"
              on:click|stopPropagation={() => selectSkill(row)}
              ><BookOpen size={15} /></button
            >{/if}
        </svelte:fragment>
      </ExpandableTable>
    </section>
    {#if selectedSkill}<aside
        class="skill-detail-panel panel"
        aria-label="技能详情"
      >
        <header class="skill-detail-header">
          <div>
            <h2>{selectedSkill.name}</h2>
            <small
              >{sourceLabel(selectedSkill.source)} · {scopeName(
                selectedSkill.scope_id
              )}</small
            >
          </div>
          <button
            class="icon-button"
            disabled={busy}
            aria-label="关闭技能详情"
            data-tooltip="关闭"
            on:click={closeDetail}><X size={16} /></button
          >
        </header>
        <nav class="skill-detail-tabs" aria-label="技能详情选项卡">
          {#each [['files', '文件'], ['report', '兼容性'], ['versions', '版本']] as [key, label]}<button
              class:active={tab === key}
              on:click={() => (tab = key as typeof tab)}>{label}</button
            >{/each}
        </nav>
        {#if detailError}<div
            class="skill-detail-section theme-status-danger"
            role="alert"
          >
            {detailError}<button
              class="secondary"
              disabled={busy}
              on:click={() => selectedSkill && selectSkill(selectedSkill)}
              >重试</button
            >
          </div>{/if}
        {#if loading}<div class="skill-detail-section" role="status">
            正在加载版本…
          </div>{:else if !selectedVersion}<div class="skill-detail-section">
            此技能暂无版本。
          </div>{:else}
          <div class="skill-detail-scroll">
            {#if tab === 'files'}<div class="skill-detail-section">
                <nav class="skill-file-tree" aria-label="技能文件树">
                  {#each selectedVersion.files as file}
                    <button
                      class:active={selectedPath === file.path}
                      aria-current={selectedPath === file.path
                        ? 'true'
                        : undefined}
                      on:click={() => readFile(file.path)}
                    >
                      <span
                        style:padding-left={`${(file.path.split('/').length - 1) * 12}px`}
                        >{file.path}</span
                      ><small>{file.size} B</small>
                    </button>
                  {/each}
                </nav>
                {#if fileLoading}<p role="status">
                    正在读取文件…
                  </p>{:else if binary}<p>
                    二进制文件不直接预览，请导出技能包查看。
                  </p>{:else}<pre
                    class="skill-file-preview">{fileText}</pre>{/if}
              </div>
            {:else if tab === 'report'}<div class="skill-detail-section">
                <h3>环境与工具声明</h3>
                <p>
                  {selectedVersion.document.frontmatter.compatibility ||
                    '未声明额外环境要求。'}
                </p>
                <p>
                  工具声明：{selectedVersion.document.frontmatter
                    .allowed_tools ?? '未指定，不额外收窄已有工具权限。'}
                </p>
                <p class="skill-hint">
                  工具声明不授予权限；未知工具需映射，脚本不可执行。最终可用能力以当前资源与工具目录为准。
                </p>
                {#each selectedVersion.issues as issue}<p
                    class:theme-status-danger={issue.severity === 'error'}
                    class:theme-status-warning={issue.severity === 'warning'}
                  >
                    {issue.path}：{issue.message}
                  </p>{/each}
                <h3>原始元数据</h3>
                <pre class="skill-file-preview">{JSON.stringify(
                    selectedVersion.document.frontmatter.fields,
                    null,
                    2
                  )}</pre>
              </div>
            {:else}<div class="skill-detail-section version-list">
                {#each versions as version}<button
                    class:selected={selectedVersion.id === version.id}
                    disabled={busy}
                    on:click={() => selectVersion(version.id)}
                    ><strong
                      >v{version.version} · {statusLabel(
                        version.status
                      )}</strong
                    ><small>{version.origin} · {version.created_at}</small
                    ></button
                  >{/each}
              </div>{/if}
          </div>
          <div class="skill-detail-meta">
            v{selectedVersion.version} · {statusLabel(selectedVersion.status)} · {selectedVersion
              .files.length} 个文件
          </div>
          <footer class="skill-detail-footer">
            {#if selectedVersion.status === 'published' && manageScopes.some((s) => s.id === scopeId)}<button
                class="secondary"
                disabled={busy}
                on:click={setDefault}>设为范围默认</button
              >{/if}
            <button class="secondary" disabled={busy} on:click={download}
              ><Download size={14} />导出</button
            >
            {#if manageScopes.length}<button
                class="secondary"
                disabled={busy}
                on:click={() => openDialog('copy')}
                ><Copy size={14} />复制</button
              >{/if}
            {#if canEdit}<button
                class="secondary"
                disabled={busy}
                on:click={startEdit}><Pencil size={14} />编辑新版本</button
              >{#if selectedVersion.status === 'draft'}<button
                  class="primary"
                  disabled={busy}
                  on:click={publish}>发布</button
                >{:else if selectedVersion.status === 'published'}<button
                  class="secondary"
                  disabled={busy}
                  on:click={() => openDialog('disable')}>停用</button
                >{/if}<button
                class="icon-button delete-action"
                disabled={busy}
                aria-label="删除技能"
                data-tooltip="删除技能"
                on:click={() => openDialog('delete')}
                ><Trash2 size={15} /></button
              >{/if}
          </footer>
        {/if}
      </aside>{/if}
  </div>
</section>
{#if uploadMode}<SkillImportDialog
    {scopeId}
    scopes={manageScopes}
    create={uploadMode === 'new'}
    onCancel={() => (uploadMode = '')}
    onImported={imported}
  />{/if}
{#if editing}<ModalDialog
    title="编辑技能新版本"
    size="large"
    {busy}
    message={editorError}
    confirmLabel="保存草稿"
    onCancel={() => (editing = false)}
    onConfirm={saveDraft}
    ><FormField label="SKILL.md" required
      ><TextArea
        bind:value={editorText}
        rows={20}
        ariaLabel="编辑 SKILL.md"
        placeholder="标准 SKILL.md"
        disabled={busy}
      /></FormField
    >
    <p class="skill-hint">
      保存生成新版本；参考资料、脚本及二进制附件原样保留。可通过导入新的完整技能包更新其他文件。
    </p></ModalDialog
  >{/if}
{#if dialog}<ModalDialog
    title={dialog === 'copy'
      ? '复制技能'
      : dialog === 'delete'
        ? '删除技能'
        : '停用版本'}
    {busy}
    message={dialogError}
    confirmLabel="确认"
    confirmVariant={dialog === 'copy' ? 'primary' : 'danger'}
    onCancel={() => (dialog = '')}
    onConfirm={confirmDialog}
  >
    {#if dialog === 'copy'}<div class="skill-import-form">
        <FormField label="目标范围" required asLabel={false}
          ><DropdownSelect
            options={scopeOptions}
            value={copyScope}
            ariaLabel="复制目标范围"
            showIcons
            iconTone="scope"
            on:change={(e) => (copyScope = String(e.detail))}
          /></FormField
        ><FormField label="平台标识" required
          ><TextInput
            bind:value={copyIdentifier}
            ariaLabel="复制技能标识"
            placeholder="例如：my-skill"
          /></FormField
        >
      </div>
    {:else if dialog === 'delete'}<p>
        删除“{selectedSkill?.name}”后不能再用于新任务。已保存的历史版本和文件保留供执行记录追溯。
      </p>{:else}<p>
        停用此版本后，新任务不能再选择它。已有执行记录不会删除。
      </p>{/if}
  </ModalDialog>{/if}
