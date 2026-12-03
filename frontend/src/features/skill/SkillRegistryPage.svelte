<script lang="ts">
  import { onDestroy } from 'svelte';
  import {
    BookOpen,
    Eye,
    ChevronRight,
    Download,
    Copy,
    Pencil,
    Plus,
    RefreshCw,
    Trash2,
    X
  } from 'lucide-svelte';
  import {
    api,
    type Resource,
    type SkillCatalogItem,
    type SkillVersion
  } from '../../lib/api';
  import { errorMessage } from '../../lib/errorMessage';
  import type { ScopeChoice } from '../../lib/scope';
  import SearchInput from '../../components/SearchInput.svelte';
  import ExpandableTable from '../../components/ExpandableTable.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import SkillImportDialog from './SkillImportDialog.svelte';
  type WorkspaceDraft = {
    files: { path: string; content: string }[];
    action: 'draft' | 'publish';
  };
  export let skills: SkillCatalogItem[] = [];
  export let resources: Resource[] = [];
  export let scopeId = '';
  export let scopeName: (id: string) => string;
  export let manageScopes: ScopeChoice[] = [];
  export let onReload: () => void | Promise<void> = () => {};
  export let onNotice: (message: string) => void;
  export let onError: (message: string) => void;
  let query = '';
  let selectedSkillId = '';
  let selectedVersion: SkillVersion | null = null;
  let versions: SkillVersion[] = [];
  let loading = false;
  let detailError = '';
  let busy = false;
  let tab: 'files' | 'report' | 'versions' | 'config' = 'files';
  let selectedPath = 'SKILL.md';
  let fileText = '';
  let binary = false;
  let fileLoading = false;
  let fileController: AbortController | null = null;
  let generation = 0;
  let uploadMode: '' | 'new' = '';
  let lastScopeId = scopeId;
  let editing = false;
  let editorError = '';
  let editorFiles: { path: string; content: string }[] = [];
  let dialog: '' | 'copy' | 'delete' | 'delete-version' | 'disable' = '';
  let dialogError = '';
  let copyScope = '';
  let copyName = '';
  let editorVersionId = '';
  let editorSourceVersionId = '';
  let configSkillId = '';
  let configStatus = 'active';
  let referenceDetail: {
    name: string;
    items: { kind: string; id: string; name: string }[];
  } | null = null;
  const referenceLabels: Record<string, string> = {
    expert: '专家版本',
    expert_group: '专家组版本',
    inspection_task: '巡检任务',
    inspection_run: '巡检执行',
    diagnosis_session: '诊断会话',
    scope_default: '范围默认',
    workflow: '工作流',
    execution: '历史执行'
  };
  const columns = [
    { key: 'name', label: '名称', width: '22%' },
    { key: 'scene', label: '场景', width: '18%' },
    { key: 'description', label: '描述' },
    { key: 'version', label: '版本', width: '88px' },
    { key: 'references', label: '引用', width: '64px' },
    { key: 'status', label: '状态', width: '72px' },
    { key: 'actions', label: '操作', width: '132px' }
  ];
  $: filteredSkills = skills.filter((s) =>
    `${s.display || s.name} ${s.name} ${s.description} ${s.tags.join(' ')}`
      .toLowerCase()
      .includes(query.trim().toLowerCase())
  );
  $: selectedSkill = skills.find((s) => s.id === selectedSkillId) ?? null;
  $: if (selectedSkill && selectedSkill.id !== configSkillId) {
    configSkillId = selectedSkill.id;
    configStatus = selectedSkill.status;
  }
  $: canEdit =
    !!selectedSkill &&
    selectedSkill.source !== 'built-in' &&
    manageScopes.some((s) => s.id === selectedSkill?.scope_id);
  $: canModifySkill = canEdit && (selectedSkill?.reference_count ?? 0) === 0;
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
  $: mcpResources = resources.filter((resource) => resource.kind === 'MCP');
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
  function skillStatusLabel(status: string) {
    return status === 'active'
      ? '启用'
      : status === 'disabled'
        ? '停用'
        : status;
  }
  function skillLabel(item: SkillCatalogItem) {
    return item.display || item.name;
  }
  function canManageRow(item: SkillCatalogItem) {
    return (
      item.source !== 'built-in' &&
      manageScopes.some((scope) => scope.id === item.scope_id)
    );
  }
  function canModifyRow(item: SkillCatalogItem) {
    return canManageRow(item) && (item.reference_count ?? 0) === 0;
  }
  async function runRowAction(
    item: SkillCatalogItem,
    action: 'view' | 'copy' | 'edit' | 'delete'
  ) {
    if (busy) return;
    await selectSkill(item);
    if (
      selectedSkillId !== item.id ||
      (action !== 'delete' && !selectedVersion)
    )
      return;
    if (action === 'copy') openDialog('copy');
    else if (action === 'edit') await startEdit();
    else if (action === 'delete') openDialog('delete');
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
  function skillVersionLabel(version: SkillVersion) {
    return (
      version.document.frontmatter.metadata?.version || `v${version.version}`
    );
  }
  function sourceSkillVersionLabel(versionID: string) {
    const version = versions.find((item) => item.id === versionID);
    return version ? skillVersionLabel(version) : '历史版本';
  }
  function nextSkillVersion(source: string) {
    return source.replace(
      /^(\s*version:\s*)["']?(\d+)\.(\d+)\.(\d+)["']?\s*$/m,
      (_, prefix, major, minor, patch) =>
        `${prefix}${major}.${minor}.${Number(patch) + 1}`
    );
  }
  async function loadEditor(version: SkillVersion, newVersion = false) {
    busy = true;
    editorError = '';
    selectedSkillId = version.skill_id;
    selectedVersion = version;
    const id = version.id;
    try {
      const files: { path: string; content: string }[] = [];
      for (const file of version.files) {
        const blob = await api.skillFile(id, file.path);
        const bytes = new Uint8Array(await blob.arrayBuffer());
        files.push({ path: file.path, content: base64(bytes) });
      }
      if (newVersion) {
        const skillFile = files.find((file) => file.path === 'SKILL.md');
        if (skillFile) {
          const source = new TextDecoder('utf-8', { fatal: true }).decode(
            Uint8Array.from(atob(skillFile.content), (char) => char.charCodeAt(0))
          );
          skillFile.content = base64(
            new TextEncoder().encode(nextSkillVersion(source))
          );
        }
      }
      if (selectedVersion?.id === id) {
        editorFiles = files;
        editorVersionId = newVersion ? '' : id;
        editorSourceVersionId = newVersion
          ? id
          : (selectedVersion.source_version_id ?? '');
        editing = true;
      }
    } catch (e) {
      detailError = errorMessage(e, '读取编辑所需文件失败');
    } finally {
      busy = false;
    }
  }
  async function startEdit(newVersion = false) {
    if (!canEdit || !selectedSkill) return;
    if (newVersion) {
      const draft = versions.find((item) => item.status === 'draft');
      const base =
        draft ?? versions.find((item) => item.status === 'published');
      if (!base) return;
      await loadEditor(base, !draft);
      return;
    }
    if (
      !canModifySkill ||
      !selectedVersion ||
      selectedVersion.status !== 'draft'
    )
      return;
    await loadEditor(selectedVersion);
  }
  async function startImportedEdit(versions: SkillVersion[]) {
    if (!versions.length) return;
    await loadEditor(versions[0]);
  }
  async function saveDraft(draft: WorkspaceDraft) {
    if (!canEdit || busy) return;
    busy = true;
    editorError = '';
    const action = draft.action;
    try {
      const body = {
        files: draft.files,
        release_note: editorVersionId
          ? selectedVersion?.release_note
          : undefined,
        source_version_id: editorSourceVersionId || undefined
      };
      const v = editorVersionId
        ? await api.updateSkillVersion(selectedSkillId, editorVersionId, body)
        : await api.createSkillVersion(selectedSkillId, body);
      const result =
        action === 'publish'
          ? await api.publishSkillVersion(selectedSkillId, v.id)
          : v;
      versions = editorVersionId
        ? versions.map((item) => (item.id === result.id ? result : item))
        : [result, ...versions];
      editing = false;
      await selectVersion(result.id);
      await onReload();
      onNotice(
        result.status === 'published'
          ? '技能已发布。'
          : editorVersionId
            ? '版本已保存。'
            : '已创建新草稿，原版本与附件保持不变。'
      );
    } catch (e) {
      editorError = errorMessage(e, '保存草稿失败');
    } finally {
      busy = false;
    }
  }
  async function saveConfig() {
    if (!canEdit || !selectedSkill || busy) return;
    busy = true;
    detailError = '';
    try {
      await api.updateSkill(selectedSkill.id, {
        status: configStatus
      });
      await onReload();
      onNotice('技能平台配置已保存。');
    } catch (e) {
      detailError = errorMessage(e, '保存技能平台配置失败');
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
  function openDialog(kind: 'copy' | 'delete' | 'delete-version' | 'disable') {
    dialog = kind;
    dialogError = '';
    copyScope =
      manageScopes.find((s) => s.id === scopeId)?.id ??
      manageScopes[0]?.id ??
      '';
    copyName = (selectedSkill?.name || 'skill') + '-copy';
  }
  async function confirmDialog() {
    if (!selectedSkill || busy) return;
    busy = true;
    dialogError = '';
    try {
      if (dialog === 'copy' && selectedVersion) {
        await api.copySkill(selectedVersion.id, copyScope, copyName);
        onNotice('已复制为可编辑草稿。');
      } else if (dialog === 'delete-version') {
        const refs = await api.capabilityReferences(
          'skills',
          selectedSkillId,
          selectedVersion!.id
        );
        if (refs.length)
          throw new Error(
            `当前版本被引用：${refs.map((r) => r.name).join('、')}`
          );
        await api.deleteCapability(
          'skills',
          selectedSkillId,
          selectedVersion!.id
        );
        await selectSkill(selectedSkill!);
        await onReload();
      } else if (dialog === 'delete') {
        const refs = await api.capabilityReferences('skills', selectedSkillId);
        if (refs.length)
          throw new Error(`技能被引用：${refs.map((r) => r.name).join('、')}`);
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
  async function imported(importedVersions: SkillVersion[], scope: string) {
    uploadMode = '';
    await onReload();
    if (importedVersions.some((item) => item.status === 'draft')) {
      await startImportedEdit(importedVersions);
      onNotice(`技能已暂存到 ${scopeName(scope)}，可继续编辑后发布。`);
      return;
    }
    onNotice(`技能已发布到 ${scopeName(scope)}。`);
  }
  async function showReferences(item: SkillCatalogItem) {
    try {
      referenceDetail = {
        name: skillLabel(item),
        items: await api.capabilityReferences('skills', item.id)
      };
    } catch (error) {
      onError(errorMessage(error, '引用详情加载失败'));
    }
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
          class="primary"
          on:click={() => (uploadMode = 'new')}
          ><Plus size={16} />新增技能</button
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
                ><strong>{row.display || row.name}</strong><small
                  >{row.name}</small
                ></span
              ></button
            >
          {:else if column.key === 'scene'}<span class="skill-scene-cell"
              ><small>{row.objects || '未指定适用对象'}</small><small
                >{row.tags.join('、') || '未设置技能标签'}</small
              ></span
            >
          {:else if column.key === 'description'}<span class="skill-description"
              >{row.description}</span
            >
          {:else if column.key === 'version'}{row.version || '—'}
          {:else if column.key === 'status'}{skillStatusLabel(row.status)}
          {:else if column.key === 'references'}{#if manageScopes.some((s) => s.id === row.scope_id)}<button
                class="text-link"
                aria-label={`查看 ${skillLabel(row)} 的引用`}
                on:click|stopPropagation={() => showReferences(row)}
                >{row.reference_count ?? 0}</button
              >{:else}{row.reference_count ?? 0}{/if}
          {:else}<div class="skill-list-actions">
              <button
                class="icon-button"
                disabled={busy}
                aria-label={`查看 ${skillLabel(row)}`}
                data-tooltip="查看"
                on:click|stopPropagation={() => void runRowAction(row, 'view')}
                ><Eye size={15} /></button
              ><button
                class="icon-button"
                disabled={busy || !manageScopes.length}
                aria-label={`复制 ${skillLabel(row)}`}
                data-tooltip="复制"
                on:click|stopPropagation={() => void runRowAction(row, 'copy')}
                ><Copy size={15} /></button
              ><button
                class="icon-button"
                disabled={busy || !canModifyRow(row)}
                aria-label={`编辑 ${skillLabel(row)}`}
                data-tooltip="编辑"
                on:click|stopPropagation={() => void runRowAction(row, 'edit')}
                ><Pencil size={15} /></button
              ><button
                class="icon-button delete-action"
                disabled={busy || !canModifyRow(row)}
                aria-label={`删除 ${skillLabel(row)}`}
                data-tooltip="删除"
                on:click|stopPropagation={() =>
                  void runRowAction(row, 'delete')}><Trash2 size={15} /></button
              >
            </div>{/if}
        </svelte:fragment>
      </ExpandableTable>
    </section>
    {#if selectedSkill}<aside
        class="skill-detail-panel panel"
        aria-label="技能详情"
      >
        <header class="skill-detail-header">
          <div>
            <h2>{selectedSkill.display || selectedSkill.name}</h2>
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
          {#each [['files', '文件'], ['config', '配置'], ['report', '兼容性'], ['versions', '版本']] as [key, label]}<button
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
            {#if canEdit}<button
                class="secondary"
                disabled={busy}
                on:click={() => openDialog('delete')}>删除技能</button
              >{/if}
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
            {:else if tab === 'config'}<div
                class="skill-detail-section skill-config"
              >
                <FormField label="所属范围"
                  ><p>{scopeName(selectedSkill.scope_id)}</p></FormField
                >
                <FormField label="技能标识" required>
                  <p>{selectedSkill.name}</p>
                </FormField>
                <FormField label="技能标签"
                  ><p>{selectedSkill.tags.join('、') || '未设置'}</p></FormField
                >
                <FormField label="启用状态" asLabel={false}>
                  {#if canEdit}<DropdownSelect
                      options={[
                        { value: 'active', label: '启用' },
                        { value: 'disabled', label: '停用' }
                      ]}
                      value={configStatus}
                      ariaLabel="技能启用状态"
                      disabled={busy}
                      on:change={(event) =>
                        (configStatus = String(event.detail))}
                    />{:else}<p>
                      {selectedSkill.status === 'active' ? '启用' : '停用'}
                    </p>{/if}
                </FormField>
                <FormField label="来源版本"
                  ><p>
                    {selectedVersion.source_version_id
                      ? `基于 ${sourceSkillVersionLabel(selectedVersion.source_version_id)}`
                      : '此版本无来源版本'}
                  </p></FormField
                >
                {#if canEdit}<div class="skill-config-actions">
                    <button
                      class="primary"
                      disabled={busy}
                      on:click={saveConfig}>保存平台配置</button
                    >
                  </div>{/if}
                <p class="skill-hint">
                  名称、简介和技能正文始终以版本中的 SKILL.md
                  为准。需改变所属范围时，请复制为目标范围的新技能，避免影响已固定的版本引用。
                </p>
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
                <p>
                  适用对象：{selectedVersion.document.frontmatter.metadata?.[
                    'objects'
                  ] || '未指定。'}
                </p>
                <p>
                  技能标签：{selectedSkill?.tags.join('、') ||
                    selectedVersion.document.frontmatter.metadata?.['tags'] ||
                    '未指定。'}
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
                      >{skillVersionLabel(version)} · {statusLabel(
                        version.status
                      )}</strong
                    ><small>{version.origin} · {version.created_at}</small
                    >{#if version.source_version_id}<small
                        >基于 {versions.find(
                          (item) => item.id === version.source_version_id
                        )
                          ? sourceSkillVersionLabel(version.source_version_id)
                          : '历史版本'}</small
                      >{/if}{#if version.release_note}<small
                        >{version.release_note}</small
                      >{/if}
                    ></button
                  >{/each}
              </div>{/if}
          </div>
          <div class="skill-detail-meta">
            {skillVersionLabel(selectedVersion)} · {statusLabel(
              selectedVersion.status
            )} · {selectedVersion.files.length} 个文件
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
                disabled={busy ||
                  !canModifySkill ||
                  selectedVersion.status !== 'draft'}
                on:click={() => startEdit()}
                ><Pencil size={14} />编辑技能</button
              ><button
                class="secondary"
                disabled={busy}
                on:click={() => startEdit(true)}
                ><Plus size={14} />新版本</button
              ><button
                class="secondary"
                disabled={busy ||
                  !canModifySkill ||
                  selectedVersion.status !== 'draft'}
                on:click={() => openDialog('delete-version')}>删除版本</button
              >{#if selectedVersion.status === 'published'}<button
                  class="secondary"
                  disabled={busy}
                  on:click={() => openDialog('disable')}>停用</button
                >{/if}<button
                class="icon-button delete-action"
                disabled={busy || !canModifySkill}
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
{#if referenceDetail}<ModalDialog
    title={`${referenceDetail.name} · 引用详情`}
    confirmLabel="关闭"
    onConfirm={() => {
      referenceDetail = null;
    }}
    onCancel={() => (referenceDetail = null)}
    ><p>按引用来源去重统计；候选匹配和独立副本不计入，历史执行记录保留。</p>
    <ul>
      {#each referenceDetail.items as ref}<li>
          {referenceLabels[ref.kind] ?? ref.kind}：{ref.name}
        </li>{:else}<li>暂无引用，可按权限编辑或删除。</li>{/each}
    </ul></ModalDialog
  >{/if}
{#if uploadMode === 'new'}<SkillImportDialog
    {scopeId}
    scopes={manageScopes}
    create
    onCancel={() => (uploadMode = '')}
    onImported={imported}
  />{/if}
{#if editing}<SkillImportDialog
    scopeId={selectedSkill?.scope_id ?? scopeId}
    scopes={manageScopes}
    workspace={{
      key:
        editorVersionId ||
        editorSourceVersionId ||
        selectedVersion?.id ||
        selectedSkillId,
      title: '编辑技能',
      message: editorError,
      scopeId: selectedSkill?.scope_id ?? scopeId,
      files: editorFiles,
      mcpResources: mcpResources.map(({ id, name }) => ({ id, name })),
      scopeReadonly: true,
      nameReadonly: true
    }}
    onCancel={() => {
      editing = false;
      editorVersionId = '';
      editorSourceVersionId = '';
    }}
    onWorkspaceSave={saveDraft}
  />{/if}
{#if dialog}<ModalDialog
    title={dialog === 'copy'
      ? '复制技能'
      : dialog === 'delete' || dialog === 'delete-version'
        ? dialog === 'delete'
          ? '删除技能'
          : '删除技能版本'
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
        ><FormField label="新技能标识" required
          ><TextInput
            bind:value={copyName}
            ariaLabel="复制后的技能标识"
            placeholder="例如：my-skill"
          /></FormField
        >
      </div>
    {:else if dialog === 'delete' || dialog === 'delete-version'}<p>
        删除{dialog === 'delete-version'
          ? '当前版本'
          : `技能“${selectedSkill?.name}”`}后不能再用于新任务。有配置引用或执行记录时禁止删除；独立副本不受影响。
      </p>{:else if dialog === 'disable'}<p>
        停用此版本后，新任务不能再选择它。已有执行记录不会删除。
      </p>{/if}
  </ModalDialog>{/if}
