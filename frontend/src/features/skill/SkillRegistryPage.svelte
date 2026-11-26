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
  import TextArea from '../../components/TextArea.svelte';
  import MarkdownEditor from '../../components/MarkdownEditor.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import FileUpload from '../../components/FileUpload.svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import SkillImportDialog from './SkillImportDialog.svelte';
  import SkillToolCatalog from './SkillToolCatalog.svelte';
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
  let uploadMode: '' | 'new' | 'import' = '';
  let lastScopeId = scopeId;
  let editing = false;
  let editorText = '';
  let editorError = '';
  let editorFiles: { path: string; content: string }[] = [];
  let dialog:
    '' | 'copy' | 'delete' | 'delete-version' | 'disable' | 'publish' = '';
  let dialogError = '';
  let copyScope = '';
  let copyIdentifier = '';
  let editorVersionId = '';
  let editorSourceVersionId = '';
  let publishNote = '';
  let editorMode: 'form' | 'raw' = 'form';
  let editorName = '';
  let editorDescription = '';
  let editorBody = '';
  let editorExtraFrontmatter = '';
  let editorApplicableObjects: string[] = [];
  let editorSelectedPath = 'SKILL.md';
  let editorFileText = '';
  let editorFileBinary = false;
  let editorReplacementFile: File | null = null;
  let editorFileDialog: '' | 'add' | 'rename' = '';
  let editorFilePath = '';
  let editorFileDialogError = '';
  let configSkillId = '';
  let configIdentifier = '';
  let configTags = '';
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
    { key: 'name', label: '名称', width: '30%' },
    { key: 'source', label: '来源', width: '90px' },
    { key: 'scope', label: '范围', width: '100px' },
    { key: 'references', label: '引用次数', width: '90px' },
    { key: 'description', label: '描述' },
    { key: 'actions', label: '操作', width: '64px' }
  ];
  const standardApplicableObjects = [
    'application',
    'Host',
    'Docker',
    'Kubernetes',
    'MCP',
    'Repository',
    'Artifact',
    'KnowledgeBase',
    'PostgreSQL',
    'MySQL',
    'Oracle',
    'OceanBase',
    'MongoDB',
    'Redis',
    'TongRDS',
    'Elasticsearch',
    'MinIO',
    'Nacos',
    'Nginx',
    'TongHttpServer',
    'Kafka',
    'RabbitMQ',
    'Prometheus',
    'Loki',
    'Tempo',
    'Jaeger',
    'Skywalking',
    'Alertmanager'
  ];
  $: filteredSkills = skills.filter((s) =>
    `${s.name} ${s.identifier} ${s.description} ${s.tags.join(' ')}`
      .toLowerCase()
      .includes(query.trim().toLowerCase())
  );
  $: selectedSkill = skills.find((s) => s.id === selectedSkillId) ?? null;
  $: if (selectedSkill && selectedSkill.id !== configSkillId) {
    configSkillId = selectedSkill.id;
    configIdentifier = selectedSkill.identifier;
    configTags = selectedSkill.tags.join(', ');
    configStatus = selectedSkill.status;
  }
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
  $: mcpResources = resources.filter((resource) => resource.kind === 'MCP');
  $: applicableObjectOptions = [
    ...standardApplicableObjects.map((value) => ({ value, label: value })),
    ...mcpResources.map((resource) => ({
      value: `MCP·${resource.id}`,
      label: `MCP · ${resource.name}`,
      description: '指定 MCP 实例'
    })),
    ...editorApplicableObjects
      .filter(
        (value) =>
          !standardApplicableObjects.includes(value) &&
          !mcpResources.some((resource) => value === `MCP·${resource.id}`)
      )
      .map((value) => ({
        value,
        label: value.startsWith('MCP·') ? `${value}（不可见或已删除）` : value
      }))
  ];
  $: selectedMCPResources = editorApplicableObjects
    .filter((value) => value.startsWith('MCP·'))
    .map((value) => {
      const id = value.slice('MCP·'.length);
      const resource = mcpResources.find((item) => item.id === id);
      return resource ? { id, name: resource.name } : null;
    })
    .filter((item): item is { id: string; name: string } => Boolean(item));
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
  function base64Bytes(value: string) {
    const raw = atob(value);
    const bytes = new Uint8Array(raw.length);
    for (let index = 0; index < raw.length; index++)
      bytes[index] = raw.charCodeAt(index);
    return bytes;
  }
  function yamlText(value: string) {
    return JSON.stringify(value.trim());
  }
  function plainYamlText(value: string) {
    const trimmed = value.trim();
    if (trimmed.startsWith('"')) {
      try {
        return String(JSON.parse(trimmed));
      } catch {
        return trimmed;
      }
    }
    return trimmed.replace(/^'(.*)'$/, '$1');
  }
  function parseEditorDocument(source: string) {
    const match = source.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?([\s\S]*)$/);
    if (!match) throw new Error('SKILL.md 必须以 YAML frontmatter 开始。');
    const lines = match[1].split(/\r?\n/);
    const take = (key: string) => {
      const index = lines.findIndex((line) => line.startsWith(`${key}:`));
      if (index < 0) return '';
      const value = lines[index].slice(key.length + 1);
      lines.splice(index, 1);
      return plainYamlText(value);
    };
    const name = take('name');
    const description = take('description');
    if (!name || !description)
      throw new Error('SKILL.md 必须包含 name 和 description。');
    return {
      name,
      description,
      extra: lines.join('\n').trim(),
      applicableObjects: splitApplicableObjects(
        metadataValue(lines.join('\n'), 'applicable-objects')
      ),
      body: match[2].replace(/^\r?\n/, '')
    };
  }
  function splitApplicableObjects(value: string) {
    return value
      .split(/[,，;；]/)
      .map((item) => item.trim())
      .filter(Boolean);
  }
  function metadataValue(frontmatter: string, key: string) {
    const lines = frontmatter.split(/\r?\n/);
    const start = lines.findIndex((line) => line.trim() === 'metadata:');
    if (start < 0) return '';
    for (let index = start + 1; index < lines.length; index++) {
      if (!/^\s/.test(lines[index])) break;
      const match = lines[index].match(new RegExp(`^\\s*${key}:\\s*(.*)$`));
      if (match) return plainYamlText(match[1]);
    }
    return '';
  }
  function withMetadataValue(frontmatter: string, key: string, value: string) {
    const lines = frontmatter ? frontmatter.split(/\r?\n/) : [];
    const start = lines.findIndex((line) => line.trim() === 'metadata:');
    if (start < 0) {
      if (!value) return frontmatter.trim();
      return [...lines.filter(Boolean), 'metadata:', `  ${key}: ${yamlText(value)}`]
        .join('\n')
        .trim();
    }
    let end = start + 1;
    while (end < lines.length && /^\s/.test(lines[end])) end++;
    const expression = new RegExp(`^\\s*${key}:`);
    const metadata = lines.slice(start + 1, end).filter((line) => !expression.test(line));
    if (value) metadata.push(`  ${key}: ${yamlText(value)}`);
    const replacement = metadata.length ? ['metadata:', ...metadata] : [];
    lines.splice(start, end - start, ...replacement);
    return lines.filter(Boolean).join('\n').trim();
  }
  function editorDocument() {
    const extra = withMetadataValue(
      editorExtraFrontmatter,
      'applicable-objects',
      editorApplicableObjects.join(', ')
    );
    const frontmatter = [
      `name: ${yamlText(editorName)}`,
      `description: ${yamlText(editorDescription)}`,
      extra
    ]
      .filter(Boolean)
      .join('\n');
    return `---\n${frontmatter}\n---\n\n${editorBody}`;
  }
  function switchEditorMode(mode: typeof editorMode) {
    if (mode === editorMode) return;
    try {
      if (mode === 'raw') {
        editorText = editorDocument();
      } else {
        const parsed = parseEditorDocument(editorText);
        editorName = parsed.name;
        editorDescription = parsed.description;
        editorExtraFrontmatter = parsed.extra;
        editorApplicableObjects = parsed.applicableObjects;
        editorBody = parsed.body;
      }
      editorMode = mode;
      editorError = '';
    } catch (e) {
      editorError = errorMessage(e, '无法切换编辑视图');
    }
  }
  function selectEditorFile(path: string) {
    const file = editorFiles.find((item) => item.path === path);
    if (!file) return;
    editorSelectedPath = path;
    editorReplacementFile = null;
    const bytes = base64Bytes(file.content);
    try {
      const text = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
      editorFileBinary = text.includes('\0');
      editorFileText = editorFileBinary ? '' : text;
    } catch {
      editorFileBinary = true;
      editorFileText = '';
    }
  }
  function updateEditorFileText(value: string) {
    editorFileText = value;
    editorFiles = editorFiles.map((file) =>
      file.path === editorSelectedPath
        ? { ...file, content: base64(new TextEncoder().encode(value)) }
        : file
    );
  }
  function validEditorPath(value: string, currentPath = '') {
    const path = value.trim().replaceAll('\\', '/');
    if (!path || path.startsWith('/') || path.includes('\0'))
      throw new Error('文件路径不能为空，且不能使用绝对路径。');
    const parts = path.split('/');
    if (parts.some((part) => !part || part === '.' || part === '..'))
      throw new Error('文件路径不能包含空目录、. 或 ..。');
    if (
      editorFiles.some(
        (file) =>
          file.path !== currentPath &&
          file.path.toLowerCase() === path.toLowerCase()
      )
    )
      throw new Error('已存在相同路径的文件。');
    return path;
  }
  function openEditorFileDialog(kind: 'add' | 'rename') {
    editorFileDialog = kind;
    editorFilePath =
      kind === 'rename' ? editorSelectedPath : 'references/new.md';
    editorFileDialogError = '';
  }
  function confirmEditorFileDialog() {
    try {
      const path = validEditorPath(
        editorFilePath,
        editorFileDialog === 'rename' ? editorSelectedPath : ''
      );
      if (editorFileDialog === 'add') {
        editorFiles = [
          ...editorFiles,
          { path, content: base64(new Uint8Array()) }
        ];
      } else {
        editorFiles = editorFiles.map((file) =>
          file.path === editorSelectedPath ? { ...file, path } : file
        );
      }
      editorSelectedPath = path;
      editorFileBinary = false;
      editorFileText = '';
      editorReplacementFile = null;
      editorFileDialog = '';
    } catch (e) {
      editorFileDialogError = errorMessage(e, '文件路径无效');
    }
  }
  function removeEditorFile() {
    if (editorSelectedPath === 'SKILL.md') return;
    editorFiles = editorFiles.filter(
      (file) => file.path !== editorSelectedPath
    );
    selectEditorFile('SKILL.md');
  }
  async function replaceEditorFile(file: File | null) {
    if (!file) return;
    const bytes = new Uint8Array(await file.arrayBuffer());
    editorFiles = editorFiles.map((item) =>
      item.path === editorSelectedPath
        ? { ...item, content: base64(bytes) }
        : item
    );
    selectEditorFile(editorSelectedPath);
  }
  async function startEdit(newVersion = false) {
    if (!canEdit || !selectedVersion) return;
    busy = true;
    editorError = '';
    const id = selectedVersion.id;
    try {
      if (!newVersion) {
        const refs = await api.capabilityReferences(
          'skills',
          selectedSkillId,
          id
        );
        if (refs.length)
          throw new Error(
            `当前版本被引用，不能直接修改：${refs.map((r) => r.name).join('、')}。请创建新版本。`
          );
      }
      const files = [];
      for (const file of selectedVersion.files) {
        const blob = await api.skillFile(id, file.path);
        const bytes = new Uint8Array(await blob.arrayBuffer());
        files.push({ path: file.path, content: base64(bytes) });
        if (file.path === 'SKILL.md') {
          editorText = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
          const parsed = parseEditorDocument(editorText);
          editorName = parsed.name;
          editorDescription = parsed.description;
          editorExtraFrontmatter = parsed.extra;
          editorApplicableObjects = parsed.applicableObjects;
          editorBody = parsed.body;
        }
      }
      if (selectedVersion?.id === id) {
        editorFiles = files;
        editorVersionId = newVersion ? '' : id;
        editorSourceVersionId = !newVersion
          ? (selectedVersion.source_version_id ?? '')
          : id;
        editorMode = 'form';
        editorSelectedPath = 'SKILL.md';
        editorFileBinary = false;
        editorReplacementFile = null;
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
      if (editorMode === 'form') editorText = editorDocument();
      const files = editorFiles.map((f) =>
        f.path === 'SKILL.md'
          ? { ...f, content: base64(new TextEncoder().encode(editorText)) }
          : f
      );
      const body = {
        files,
        release_note: editorVersionId
          ? selectedVersion?.release_note
          : undefined,
        source_version_id: editorSourceVersionId || undefined
      };
      const v = editorVersionId
        ? await api.updateSkillVersion(selectedSkillId, editorVersionId, body)
        : await api.createSkillVersion(selectedSkillId, body);
      versions = editorVersionId
        ? versions.map((item) => (item.id === v.id ? v : item))
        : [v, ...versions];
      editing = false;
      await selectVersion(v.id);
      await onReload();
      onNotice(
        editorVersionId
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
        identifier: configIdentifier,
        tags: configTags
          .split(',')
          .map((item) => item.trim())
          .filter(Boolean),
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
  async function publish() {
    if (!selectedVersion || !canEdit) return false;
    busy = true;
    try {
      const v = await api.publishSkillVersion(
        selectedSkillId,
        selectedVersion.id,
        publishNote
      );
      selectedVersion = v;
      versions = versions.map((x) => (x.id === v.id ? v : x));
      await onReload();
      onNotice('技能版本已发布');
      return true;
    } catch (e) {
      detailError = errorMessage(e, '发布失败');
      return false;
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
      } else if (dialog === 'publish') {
        if (!(await publish())) return;
        dialog = '';
        return;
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
  async function showReferences(item: SkillCatalogItem) {
    try {
      referenceDetail = {
        name: item.name,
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
          {:else if column.key === 'references'}{#if manageScopes.some((s) => s.id === row.scope_id)}<button
                class="text-link"
                aria-label={`查看 ${row.name} 的引用`}
                on:click|stopPropagation={() => showReferences(row)}
                >{row.reference_count ?? 0}</button
              >{:else}{row.reference_count ?? 0}{/if}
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
                <FormField label="平台标识" required>
                  {#if canEdit}<TextInput
                      bind:value={configIdentifier}
                      ariaLabel="技能平台标识"
                      disabled={busy}
                    />{:else}<p>{selectedSkill.identifier}</p>{/if}
                </FormField>
                <FormField label="标签">
                  {#if canEdit}<TextInput
                      bind:value={configTags}
                      ariaLabel="技能标签"
                      placeholder="用逗号分隔"
                      disabled={busy}
                    />{:else}<p>
                      {selectedSkill.tags.join('、') || '未设置'}
                    </p>{/if}
                </FormField>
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
                      ? `基于 ${versions.find((item) => item.id === selectedVersion?.source_version_id)?.version ? `v${versions.find((item) => item.id === selectedVersion?.source_version_id)?.version}` : '历史版本'}`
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
                    >{#if version.source_version_id}<small
                        >基于 {versions.find(
                          (item) => item.id === version.source_version_id
                        )?.version
                          ? `v${versions.find((item) => item.id === version.source_version_id)?.version}`
                          : '历史版本'}</small
                      >{/if}{#if version.release_note}<small
                        >{version.release_note}</small
                      >{/if}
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
                on:click={() => startEdit()}
                ><Pencil size={14} />编辑版本</button
              ><button
                class="secondary"
                disabled={busy}
                on:click={() => startEdit(true)}>新版本</button
              ><button
                class="secondary"
                disabled={busy}
                on:click={() => openDialog('delete-version')}>删除版本</button
              >{#if selectedVersion.status === 'draft'}<button
                  class="primary"
                  disabled={busy}
                  on:click={() => {
                    publishNote = selectedVersion?.release_note || '';
                    dialog = 'publish';
                  }}>发布</button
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
{#if uploadMode}<SkillImportDialog
    {scopeId}
    scopes={manageScopes}
    create={uploadMode === 'new'}
    onCancel={() => (uploadMode = '')}
    onImported={imported}
  />{/if}
{#if editing}<ModalDialog
    title={editorVersionId ? '编辑技能版本' : '创建技能新版本'}
    size="large"
    {busy}
    message={editorError}
    confirmLabel={editorVersionId ? '保存修改' : '保存草稿'}
    onCancel={() => {
      editing = false;
      editorVersionId = '';
      editorSourceVersionId = '';
    }}
    onConfirm={saveDraft}
    ><nav class="skill-detail-tabs skill-editor-tabs" aria-label="技能编辑模式">
      <button
        class:active={editorMode === 'form'}
        on:click={() => switchEditorMode('form')}>常规编辑</button
      ><button
        class:active={editorMode === 'raw'}
        on:click={() => switchEditorMode('raw')}>原始 SKILL.md</button
      >
    </nav>
    <div class="skill-editor-layout">
      <div class="skill-editor-main">
        {#if editorFiles.length > 1}<nav
            class="skill-file-tree skill-editor-files"
            aria-label="技能编辑文件树"
          >
            {#each editorFiles as file}
              <button
                class:active={editorSelectedPath === file.path}
                on:click={() => selectEditorFile(file.path)}>{file.path}</button
              >
            {/each}
          </nav>{/if}
        <div class="skill-editor-file-actions">
          <button
            class="secondary"
            type="button"
            disabled={busy}
            on:click={() => openEditorFileDialog('add')}
            ><Plus size={14} />添加文件</button
          >
          {#if editorSelectedPath !== 'SKILL.md'}<button
              class="secondary"
              type="button"
              disabled={busy}
              on:click={() => openEditorFileDialog('rename')}
              ><Pencil size={14} />重命名</button
            ><button
              class="icon-button delete-action"
              type="button"
              disabled={busy}
              aria-label={`删除 ${editorSelectedPath}`}
              data-tooltip="删除文件"
              on:click={removeEditorFile}><Trash2 size={15} /></button
            >{/if}
        </div>
        {#if editorSelectedPath === 'SKILL.md' && editorMode === 'form'}<div
            class="skill-editor-form"
          >
            <FormField label="名称" required
              ><TextInput
                bind:value={editorName}
                ariaLabel="技能名称"
                disabled={busy}
              /></FormField
            ><FormField label="简介" required
              ><TextInput
                bind:value={editorDescription}
                ariaLabel="技能简介"
                disabled={busy}
              /></FormField
            ><FormField label="适用对象" asLabel={false}
              ><DropdownSelect
                bind:value={editorApplicableObjects}
                options={applicableObjectOptions}
                multiple
                taggedSelection
                searchable
                allowCustom
                placeholder="选择或输入适用对象，按回车添加"
                ariaLabel="适用对象"
                disabled={busy}
              />
              <p class="skill-hint">
                多项适用对象按“或”匹配。选择具体 MCP 会将其写为稳定的 MCP·资源 ID；它进入诊断上下文时，对应技能才会成为候选。
              </p></FormField
            ><FormField label="正文" required asLabel={false}
              ><MarkdownEditor
                bind:value={editorBody}
                rows={18}
                ariaLabel="技能 Markdown 正文"
                placeholder="以 Markdown 描述技能的调查方法、边界和报告要求"
                disabled={busy}
              /></FormField
            >
          </div>
        {:else if editorSelectedPath === 'SKILL.md'}<FormField
            label="SKILL.md"
            required
            ><TextArea
              bind:value={editorText}
              rows={24}
              ariaLabel="编辑原始 SKILL.md"
              placeholder="标准 SKILL.md"
              disabled={busy}
            /></FormField
          >{:else if editorFileBinary}<div class="skill-editor-form">
            <p class="skill-hint">
              二进制文件不直接编辑，可选择新文件替换当前内容。
            </p>
            <FileUpload
              bind:file={editorReplacementFile}
              ariaLabel={`替换 ${editorSelectedPath}`}
              placeholder="选择替换文件"
              disabled={busy}
              on:change={(event) => replaceEditorFile(event.detail)}
            />
          </div>{:else}<FormField label={editorSelectedPath} required
            ><TextArea
              value={editorFileText}
              rows={20}
              ariaLabel={`编辑 ${editorSelectedPath}`}
              disabled={busy}
              on:input={(event) =>
                updateEditorFileText(
                  (event.detail.target as HTMLTextAreaElement).value
                )}
            /></FormField
          >{/if}
        {#if editorSelectedPath !== 'SKILL.md' && !editorFileBinary}<FormField
            label="替换文件"
            asLabel={false}
            ><FileUpload
              bind:file={editorReplacementFile}
              ariaLabel={`替换 ${editorSelectedPath}`}
              placeholder="选择新文件以替换当前内容"
              disabled={busy}
              on:change={(event) => replaceEditorFile(event.detail)}
            /></FormField
          >{/if}
        <p class="skill-hint">
          未引用的版本可直接修改；已有配置或执行引用的版本需创建新版本。附属文件可新增、重命名、删除或替换，历史执行使用的内容不会改变。
        </p>
      </div>
      <SkillToolCatalog
        applicableObjects={editorApplicableObjects}
        mcpResources={selectedMCPResources}
      />
    </div></ModalDialog
  >{/if}
{#if editorFileDialog}<ModalDialog
    title={editorFileDialog === 'add' ? '添加技能文件' : '重命名技能文件'}
    size="small"
    message={editorFileDialogError}
    confirmLabel="确认"
    onCancel={() => (editorFileDialog = '')}
    onConfirm={confirmEditorFileDialog}
    ><FormField label="文件路径" required
      ><TextInput
        bind:value={editorFilePath}
        ariaLabel="技能文件路径"
        placeholder="例如：references/example.md"
      /></FormField
    >
    <p class="skill-hint">
      路径相对技能根目录，不能包含绝对路径、`..` 或重复文件名。
    </p>
  </ModalDialog>{/if}
{#if dialog}<ModalDialog
    title={dialog === 'copy'
      ? '复制技能'
      : dialog === 'delete' || dialog === 'delete-version'
        ? dialog === 'delete'
          ? '删除技能'
          : '删除技能版本'
        : dialog === 'disable'
          ? '停用版本'
          : '发布技能版本'}
    {busy}
    message={dialogError}
    confirmLabel="确认"
    confirmVariant={dialog === 'copy' || dialog === 'publish'
      ? 'primary'
      : 'danger'}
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
    {:else if dialog === 'delete' || dialog === 'delete-version'}<p>
        删除{dialog === 'delete-version'
          ? '当前版本'
          : `技能“${selectedSkill?.name}”`}后不能再用于新任务。有配置引用或执行记录时禁止删除；独立副本不受影响。
      </p>{:else if dialog === 'disable'}<p>
        停用此版本后，新任务不能再选择它。已有执行记录不会删除。
      </p>{:else}<FormField label="发布说明" asLabel={false}
        ><TextArea
          bind:value={publishNote}
          rows={3}
          ariaLabel="技能发布说明"
          placeholder="说明本次版本的主要变更"
          disabled={busy}
        /></FormField
      >{/if}
  </ModalDialog>{/if}
