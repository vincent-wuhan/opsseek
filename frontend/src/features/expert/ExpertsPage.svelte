<script lang="ts">
  import Tabs from '../../components/Tabs.svelte';
  import FormActions from '../../components/FormActions.svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import {
    Bot,
    Check,
    ChevronRight,
    Copy,
    Edit3,
    Plus,
    RefreshCw,
    Shield,
    ShieldCheck,
    Star,
    X
  } from 'lucide-svelte';
  import {
    api,
    type ExpertCatalogItem,
    type ExpertVersion
  } from '../../lib/api';
  import { errorMessage as formatErrorMessage } from '../../lib/errorMessage';
  import SearchInput from '../../components/SearchInput.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import TagList from '../../components/TagList.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import { resourceDomainKinds } from '../../lib/resources';

  export let profiles: ExpertCatalogItem[] = [];
  export let scopeId = '';
  export let scopeName: (id: string) => string;
  export let formatDate: (value: string) => string;
  export let onReload: () => void | Promise<void> = () => {};
  export let onNotice: (message: string) => void;
  export let onError: (message: string) => void;

  let query = '';
  let selectedProfileId = '';
  let selectedVersionId = '';
  let versions: ExpertVersion[] = [];
  let profileInstruction = '';
  let profileCapabilities = 'text, tool_calling, stream';
  let profileAllowedTools = '';
  let profileRole = 'worker';
  let profileDomainValue = '';
  let profileTags = '';
  let profileWorkerExpertIds: string[] = [];
  let profileInputSchema = '{"type":"object","additionalProperties":true}';
  let profileOutputSchema = '{"type":"object","additionalProperties":true}';
  let detailTab: 'overview' | 'versions' | 'contract' = 'overview';
  let editorOpen = false;
  let busy = false;
  let loading = false;
  let favoriteIds: string[] = [];
  let expertFilter: 'all' | 'manager' | 'worker' = 'all';
  let createExpertOpen = false;
  let createExpertBusy = false;
  let createIdentifier = '';
  let createName = '';
  let createDescription = '';
  let createTags = '';
  let createRole: 'worker' | 'manager' = 'worker';
  let createDomain = '';
  let createWorkerExpertIds: string[] = [];
  let createInstruction = '';
  const domainSuggestions = [...resourceDomainKinds];
  const expertTagSuggestions = [
    '内置',
    '只读',
    '跨域',
    '数据库',
    '基础设施',
    '巡检',
    '安全',
    '性能',
    '容量',
    '可委派'
  ];

  $: filteredProfiles = profiles.filter((profile) =>
    `${profile.identifier} ${profile.name} ${profile.tags.join(' ')} ${profile.description} ${profile.status} ${scopeName(profile.scope_id)}`
      .toLowerCase()
      .includes(query.trim().toLowerCase())
  );
  $: visibleProfiles = filteredProfiles.filter(
    (profile) =>
      expertFilter === 'all' ||
      profileType(profile).toLowerCase() === expertFilter
  );
  $: selectedProfile =
    profiles.find((profile) => profile.id === selectedProfileId) ?? null;
  $: selectedVersion =
    versions.find((version) => version.id === selectedVersionId) ?? null;
  function describeError(error: unknown, fallback: string) {
    return formatErrorMessage(error, fallback, {
      forbidden: '当前账号没有执行此操作的权限。',
      unauthorized: '会话已过期，请重新登录。',
      invalidJson: '配置必须是有效的 JSON 对象。'
    });
  }
  function selectedConfig(key: string, fallback: unknown = '') {
    return (
      selectedVersion?.config?.[key] ??
      selectedProfile?.config?.[key] ??
      fallback
    );
  }
  function configText(key: string, fallback = '') {
    const value = selectedConfig(key, fallback);
    return Array.isArray(value) ? value.join(', ') : String(value ?? fallback);
  }
  function profileType(profile: ExpertCatalogItem) {
    const role = String(profile.config?.role ?? '').toLowerCase();
    if (role === 'manager') return 'Manager';
    if (role === 'worker') return 'Worker';
    return /manager|管理|协同|审计/i.test(
      `${profile.name} ${profile.description}`
    )
      ? 'Manager'
      : 'Worker';
  }
  function profileEngine(profile: ExpertCatalogItem) {
    return String(
      profile.config?.engine ??
        profile.config?.provider ??
        (profileType(profile) === 'Manager' ? 'Anthropic AI SDK' : '默认引擎')
    );
  }
  function profileDomain(profile: ExpertCatalogItem) {
    return String(
      profile.config?.domain ??
        profile.config?.resource_kind ??
        (profile.name.replace(/专家|协同|审计|诊断|优化/g, '').trim() || '通用')
    );
  }
  function profileCapabilitiesText(profile: ExpertCatalogItem) {
    return String(
      profile.config?.capabilities ??
        profile.config?.skills ??
        (profileType(profile) === 'Manager' ? '理解 · 分派 · 汇总' : '资源诊断')
    );
  }
  function profileDisplayTags(profile: ExpertCatalogItem) {
    const tags = [...profile.tags];
    if (profile.status === 'active' && !tags.includes('内置'))
      tags.unshift('内置');
    return tags;
  }
  function profileVersionLabel(profile: ExpertCatalogItem) {
    const version = profile.config?.version;
    return version === undefined || version === null || version === ''
      ? '版本待定'
      : `v${version}`;
  }
  function toggleFavorite(id: string) {
    favoriteIds = favoriteIds.includes(id)
      ? favoriteIds.filter((item) => item !== id)
      : [...favoriteIds, id];
  }
  async function loadVersions(profileID = selectedProfileId, open = false) {
    if (!profileID) return;
    loading = true;
    try {
      versions = await api.expertVersions(profileID);
      selectedVersionId =
        versions.find((item) => item.status === 'published')?.id ||
        versions[0]?.id ||
        '';
      if (open) {
        selectedProfileId = profileID;
        detailTab = 'overview';
        editorOpen = false;
      }
    } catch (error) {
      onError(describeError(error, 'Expert 版本加载失败'));
    } finally {
      loading = false;
    }
  }
  function selectProfile(profile: ExpertCatalogItem) {
    selectedProfileId = profile.id;
    void loadVersions(profile.id, true);
  }
  async function refreshProfiles() {
    await onReload();
    if (selectedProfileId) await loadVersions();
  }
  async function openEdit(profile: ExpertCatalogItem) {
    await loadVersions(profile.id, true);
    resetEditor(versions.find((item) => item.id === selectedVersionId));
    editorOpen = true;
  }
  function resetEditor(version = selectedVersion) {
    const config = version?.config ?? {};
    profileInstruction = String(config.instruction ?? '');
    profileCapabilities = Array.isArray(config.capabilities)
      ? config.capabilities.join(', ')
      : String(config.capabilities ?? 'text, tool_calling, stream');
    profileAllowedTools = Array.isArray(config.allowed_tools)
      ? config.allowed_tools.join(', ')
      : String(config.allowed_tools ?? '');
    profileRole = String(
      config.role ??
        (selectedProfile && profileType(selectedProfile) === 'Manager'
          ? 'manager'
          : 'worker')
    );
    profileDomainValue = String(config.domain ?? config.resource_kind ?? '');
    profileTags = selectedProfile?.tags?.join(', ') ?? '';
    profileWorkerExpertIds = Array.isArray(config.worker_expert_ids)
      ? config.worker_expert_ids.map(String)
      : [];
    profileInputSchema = JSON.stringify(
      config.input_schema ?? { type: 'object', additionalProperties: true },
      null,
      2
    );
    profileOutputSchema = JSON.stringify(
      config.output_schema ?? { type: 'object', additionalProperties: true },
      null,
      2
    );
  }
  function startCreate() {
    createIdentifier = '';
    createName = '';
    createDescription = '';
    createTags = '';
    createRole = expertFilter === 'manager' ? 'manager' : 'worker';
    createDomain = '';
    createWorkerExpertIds = [];
    createInstruction = '';
    createExpertOpen = true;
  }
  async function createExpert() {
    if (
      !scopeId ||
      !createIdentifier.trim() ||
      !createName.trim() ||
      !createInstruction.trim()
    )
      return;
    createExpertBusy = true;
    onError('');
    try {
      const config = {
        description: createDescription.trim(),
        version: 1,
        instruction: createInstruction.trim(),
        capabilities: ['text', 'tool_calling', 'stream'],
        allowed_tools: [],
        role: createRole,
        domain: createRole === 'worker' ? createDomain.trim() : '',
        worker_expert_ids:
          createRole === 'manager' ? createWorkerExpertIds : [],
        input_schema: { type: 'object', additionalProperties: true },
        output_schema: { type: 'object', additionalProperties: true },
        enabled: true
      };
      const item = await api.createExpert({
        scope_id: scopeId,
        identifier: createIdentifier.trim(),
        name: createName.trim(),
        description: createDescription.trim(),
        tags: createTags
          .split(',')
          .map((item) => item.trim())
          .filter(Boolean),
        config,
        status: 'active'
      });
      createExpertOpen = false;
      await onReload();
      selectedProfileId = item.id;
      await loadVersions(item.id, true);
      onNotice(`专家“${item.name}”已创建`);
    } catch (error) {
      onError(describeError(error, '新增专家失败'));
    } finally {
      createExpertBusy = false;
    }
  }
  function startEdit() {
    resetEditor();
    editorOpen = true;
  }
  async function createVersion() {
    if (!selectedProfileId || !profileInstruction.trim()) return;
    busy = true;
    onError('');
    try {
      const config = {
        version: 1,
        instruction: profileInstruction.trim(),
        capabilities: profileCapabilities
          .split(',')
          .map((item) => item.trim())
          .filter(Boolean),
        allowed_tools:
          profileRole === 'worker'
            ? profileAllowedTools
                .split(',')
                .map((item) => item.trim())
                .filter(Boolean)
            : [],
        role: profileRole,
        domain: profileRole === 'worker' ? profileDomainValue.trim() : '',
        worker_expert_ids:
          profileRole === 'manager' ? profileWorkerExpertIds : [],
        input_schema: JSON.parse(profileInputSchema),
        output_schema: JSON.parse(profileOutputSchema),
        enabled: true
      };
      if (selectedProfile) {
        await api.updateExpert(selectedProfile.id, {
          description: selectedProfile.description,
          tags: profileTags
            .split(',')
            .map((item) => item.trim())
            .filter(Boolean)
        });
      }
      const version = await api.createExpertVersion(selectedProfileId, config);
      selectedVersionId = version.id;
      versions = [version, ...versions];
      editorOpen = false;
      await onReload();
      onNotice(`专家 v${version.version} 草稿已创建`);
    } catch (error) {
      onError(describeError(error, '创建专家版本失败'));
    } finally {
      busy = false;
    }
  }
  async function publishVersion() {
    if (!selectedProfileId || !selectedVersionId) return;
    busy = true;
    onError('');
    try {
      await api.publishExpertVersion(selectedProfileId, selectedVersionId);
      await loadVersions();
      onNotice('Expert 版本已发布');
    } catch (error) {
      onError(describeError(error, '发布 Expert 版本失败'));
    } finally {
      busy = false;
    }
  }
  function closeDetail() {
    selectedProfileId = '';
    selectedVersionId = '';
    versions = [];
    editorOpen = false;
  }
</script>

<section class="expert-page">
  <header class="expert-page-header">
    <div>
      <div class="expert-title">
        <Shield size={21} aria-hidden="true" />
        <h1>专家库</h1>
      </div>
      <p>
        专家库 · 共 {profiles.length} 个，已匹配 {filteredProfiles.length}。职能
        Agent 负责拆解与汇总，资源 Agent 执行域内诊断。
      </p>
    </div>
    <div class="expert-header-actions">
      <button class="secondary" type="button" on:click={refreshProfiles}
        ><RefreshCw size={15} />刷新</button
      ><button class="primary" type="button" on:click={startCreate}
        ><Plus size={16} />新增专家</button
      >
    </div>
  </header>
  <div class="expert-toolbar">
    <SearchInput
      bind:value={query}
      width="min(288px, 100%)"
      height="40px"
      placeholder="搜索名称 / 领域 / 提示词"
      ariaLabel="搜索专家"
    />
    <div class="expert-type-filters" aria-label="专家类型">
      <button
        class:active={expertFilter === 'all'}
        type="button"
        on:click={() => (expertFilter = 'all')}>全部</button
      >
      <button
        class:active={expertFilter === 'manager'}
        type="button"
        on:click={() => (expertFilter = 'manager')}>职能专家</button
      >
      <button
        class:active={expertFilter === 'worker'}
        type="button"
        on:click={() => (expertFilter = 'worker')}>资源专家</button
      >
    </div>
    <span class="expert-toolbar-count"
      >{favoriteIds.length} 个收藏 · {visibleProfiles.length} / {profiles.length}
      个专家</span
    >
  </div>
  {#if createExpertOpen}
    <ModalDialog
      title="新增专家"
      description="创建一个可用于诊断编排的职能专家或资源专家。"
      confirmLabel="创建"
      confirmForm="create-expert-form"
      busy={createExpertBusy}
      confirmDisabled={!scopeId ||
        !createIdentifier.trim() ||
        !createName.trim() ||
        !createInstruction.trim() ||
        (createRole === 'worker' && !createDomain.trim()) ||
        (createRole === 'manager' && createWorkerExpertIds.length === 0)}
      onCancel={() => (createExpertOpen = false)}
    >
      <form
        id="create-expert-form"
        class="expert-editor-form"
        on:submit|preventDefault={createExpert}
      >
        <div class="expert-editor-grid">
          <FormField label="唯一标识" required
            ><TextInput
              bind:value={createIdentifier}
              required
              placeholder="如 postgres-health"
              ariaLabel="专家唯一标识"
            /></FormField
          >
          <FormField label="专家名称" required
            ><TextInput
              bind:value={createName}
              required
              placeholder="如 PostgreSQL诊断"
              ariaLabel="专家名称"
            /></FormField
          >
        </div>
        <div class="expert-editor-grid">
          <FormField label="专家职责" required asLabel={false}
            ><DropdownSelect
              bind:value={createRole}
              options={[
                { value: 'worker', label: '资源专家 · Worker' },
                { value: 'manager', label: '职能专家 · Manager' }
              ]}
              ariaLabel="专家职责"
            /></FormField
          >
          {#if createRole === 'worker'}<FormField
              label="资源领域"
              required
              asLabel={false}
              ><TextInput
                bind:value={createDomain}
                tagged
                tagSeparators={[',']}
                suggestions={domainSuggestions}
                required
                placeholder="选择或输入资源领域，回车确认"
                ariaLabel="资源领域"
              /></FormField
            >{:else}<FormField label="可委派资源专家" required asLabel={false}
              ><DropdownSelect
                bind:value={createWorkerExpertIds}
                options={profiles
                  .filter(
                    (profile) =>
                      profile.status === 'active' &&
                      profileType(profile) === 'Worker'
                  )
                  .map((profile) => ({
                    value: profile.id,
                    label: `${profile.name}（${profile.identifier}） · ${profileDomain(profile)}`
                  }))}
                multiple
                taggedSelection
                reorderableSelection
                searchable
                placeholder="选择资源专家"
                ariaLabel="可委派资源专家"
              /></FormField
            >{/if}
        </div>
        <FormField label="专家标签" asLabel={false}
          ><TextInput
            bind:value={createTags}
            tagged
            tagSeparators={[',']}
            suggestions={expertTagSuggestions}
            placeholder="选择或输入标签，回车确认"
            ariaLabel="专家标签"
          /></FormField
        >
        <FormField label="专家说明"
          ><TextArea
            bind:value={createDescription}
            rows={3}
            placeholder="说明职责范围和使用场景"
          /></FormField
        >
        <FormField label="专家指令" required
          ><TextArea
            bind:value={createInstruction}
            rows={6}
            required
            placeholder="描述诊断范围、判断原则和输出要求"
          /></FormField
        >
      </form>
    </ModalDialog>
  {/if}
  {#if visibleProfiles.length === 0}<div class="expert-empty panel">
      <Bot size={28} /><strong>没有匹配的专家</strong><span
        >请调整搜索条件，或选择一个已有专家创建版本。</span
      >
    </div>{/if}
  {#if visibleProfiles.length > 0}<div class="expert-card-grid">
      {#each visibleProfiles as profile}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex a11y_no_noninteractive_element_interactions a11y_no_noninteractive_element_to_interactive_role -->
        <article
          class:selected={selectedProfileId === profile.id}
          class="expert-card expert-band-card"
          on:click={() => selectProfile(profile)}
          role="button"
          tabindex="0"
          on:keydown={(event) =>
            (event.key === 'Enter' || event.key === ' ') &&
            selectProfile(profile)}
        >
          <div class="expert-card-band">
            <div class="expert-card-band-main">
              <Bot size={16} aria-hidden="true" />
              <div class="expert-card-name">
                <h2>{profile.name}</h2>
                <small>{profile.identifier}</small>
              </div>
            </div>
            <div class="expert-card-band-meta">
              <span
                class={`expert-card-type ${profileType(profile).toLowerCase()}`}
                >{profileType(profile) === 'Manager'
                  ? '职能专家'
                  : '资源专家'}</span
              >
              <button
                class="icon-button"
                type="button"
                aria-label="收藏专家"
                on:click|stopPropagation={() => toggleFavorite(profile.id)}
                ><Star
                  size={15}
                  fill={favoriteIds.includes(profile.id)
                    ? 'currentColor'
                    : 'none'}
                /></button
              >
            </div>
          </div>
          <div class="expert-card-body">
            <div class="expert-card-domain">
              <span>资源领域</span><strong>{profileDomain(profile)}</strong>
            </div>
            <TagList
              tags={profileDisplayTags(profile)}
              className="expert-card-tags"
              ariaLabel="专家标签"
              maxItems={4}
            />
            <p class="expert-card-description">
              {profile.description ||
                (profileType(profile) === 'Manager'
                  ? '负责拆解问题、委派资源专家并汇总诊断结论。'
                  : '负责指定资源领域的只读诊断与证据分析。')}
            </p>
          </div>
          <div class="expert-card-footer">
            <div class="expert-card-status">
              <span class:active={profile.status === 'active'}
                >{profile.status === 'active' ? '已启用' : profile.status}</span
              ><small>{profileVersionLabel(profile)}</small>
            </div>
            <div class="expert-card-actions">
              <button
                class="primary"
                type="button"
                on:click|stopPropagation={() =>
                  onNotice(`已选择专家：${profile.name}`)}
                ><Bot size={14} />使用</button
              ><button
                class="secondary"
                type="button"
                on:click|stopPropagation={() => openEdit(profile)}
                ><Edit3 size={14} />编辑</button
              >
            </div>
          </div>
        </article>{/each}
    </div>{/if}
  {#if selectedProfile}<aside class="expert-detail-panel panel">
      <div class="expert-detail-header">
        <div>
          <p class="eyebrow">EXPERT PROFILE</p>
          <h2>{selectedProfile.name}</h2>
          <small
            >{profileType(selectedProfile)} · {scopeName(
              selectedProfile.scope_id
            )}</small
          >
        </div>
        <button
          class="icon-button"
          type="button"
          aria-label="关闭详情"
          on:click={closeDetail}><X size={17} /></button
        >
      </div>
      <div class="expert-detail-meta">
        <span class="expert-built-in"
          >{selectedProfile.status === 'active'
            ? '内置'
            : selectedProfile.status}</span
        ><span>{versions.length} 个版本</span><span
          >{profileEngine(selectedProfile)}</span
        >
      </div>
      <Tabs
        className="expert-detail-tabs"
        value={detailTab}
        ariaLabel="Expert 详情"
        items={[
          { value: 'overview', label: '概览' },
          { value: 'contract', label: '配置契约' },
          { value: 'versions', label: '版本历史' }
        ]}
        onChange={(value) => (detailTab = value as typeof detailTab)}
      />
      <div class="expert-detail-scroll">
        {#if loading}<div class="expert-detail-empty">
            正在加载版本...
          </div>{:else if detailTab === 'overview'}<section
            class="expert-detail-section"
          >
            <h3>说明</h3>
            <p>{selectedProfile.description || '暂无专家说明。'}</p>
          </section>
          <section class="expert-detail-section">
            <h3>专家能力</h3>
            <div class="expert-detail-chips">
              <span>{profileType(selectedProfile)}</span><span
                >{profileDomain(selectedProfile)}</span
              ><span>{profileCapabilitiesText(selectedProfile)}</span>
            </div>
          </section>
          <section class="expert-detail-section">
            <h3>当前版本</h3>
            <div class="expert-version-summary">
              <strong
                >{selectedVersion
                  ? `v${selectedVersion.version}`
                  : '尚未创建版本'}</strong
              ><span
                >{selectedVersion
                  ? selectedVersion.status === 'published'
                    ? '已发布'
                    : '草稿'
                  : '创建版本后可供 Engine 使用'}</span
              >
            </div>
            <p>
              {selectedVersion
                ? String(selectedVersion.config.instruction || '暂无专家指令。')
                : '请在右下角创建第一个版本。'}
            </p>
          </section>{:else if detailTab === 'contract'}<section
            class="expert-detail-section"
          >
            <h3>模型能力</h3>
            <pre>{JSON.stringify(
                selectedVersion?.config.capabilities ??
                  selectedProfile.config.capabilities ??
                  [],
                null,
                2
              )}</pre>
          </section>
          <section class="expert-detail-section">
            <h3>允许工具</h3>
            <pre>{JSON.stringify(
                selectedVersion?.config.allowed_tools ??
                  selectedProfile.config.allowed_tools ??
                  [],
                null,
                2
              )}</pre>
          </section>{:else}<section class="expert-detail-section">
            <div class="expert-version-list">
              {#each versions as version}<button
                  class:selected={version.id === selectedVersionId}
                  on:click={() => (selectedVersionId = version.id)}
                  ><span
                    ><strong>v{version.version}</strong><small
                      >{version.status === 'published'
                        ? '已发布'
                        : version.status === 'disabled'
                          ? '已停用'
                          : '草稿'} · {formatDate(version.created_at)}</small
                    ></span
                  ><ChevronRight size={14} /></button
                >{:else}<span class="muted-copy">暂无版本历史。</span>{/each}
            </div>
          </section>{/if}
      </div>
      <FormActions className="expert-detail-footer">
        <button
          class="secondary"
          type="button"
          on:click={publishVersion}
          disabled={busy ||
            !selectedVersionId ||
            selectedVersion?.status === 'published'}
          ><ShieldCheck size={14} />发布版本</button
        ><button class="primary" type="button" on:click={startEdit}
          ><Edit3 size={14} />编辑</button
        >
      </FormActions>
      {#if editorOpen}<ModalDialog
          title="新增专家版本"
          description={`为“${selectedProfile.name}”创建新的专家版本草稿。`}
          confirmLabel="创建"
          confirmForm="expert-version-form"
          {busy}
          confirmDisabled={!selectedProfileId}
          onCancel={() => (editorOpen = false)}
        >
          <form
            id="expert-version-form"
            class="expert-editor-form"
            on:submit|preventDefault={createVersion}
          >
            <FormField label="专家指令" required
              ><TextArea
                bind:value={profileInstruction}
                rows={9}
                required
                placeholder="描述诊断范围、判断原则和输出要求"
              /></FormField
            >
            <div class="expert-editor-grid">
              <FormField label="模型能力"
                ><TextInput
                  bind:value={profileCapabilities}
                  placeholder="text, tool_calling, stream"
                  ariaLabel="模型能力"
                /></FormField
              >{#if profileRole === 'worker'}<FormField label="允许工具"
                  ><TextInput
                    bind:value={profileAllowedTools}
                    placeholder="connector_postgresql_inspect"
                    ariaLabel="允许工具"
                  /></FormField
                >{/if}
            </div>
            <div class="expert-editor-grid">
              <FormField label="专家职责" asLabel={false}
                ><DropdownSelect
                  bind:value={profileRole}
                  options={[
                    { value: 'worker', label: '资源专家 · Worker' },
                    { value: 'manager', label: '职能专家 · Manager' }
                  ]}
                  ariaLabel="专家职责"
                /></FormField
              >
              {#if profileRole === 'worker'}<FormField
                  label="资源领域"
                  required
                  asLabel={false}
                  ><TextInput
                    bind:value={profileDomainValue}
                    tagged
                    tagSeparators={[',']}
                    suggestions={domainSuggestions}
                    required
                    placeholder="选择或输入资源领域，回车确认"
                    ariaLabel="资源领域"
                  /></FormField
                >{:else}<FormField
                  label="可委派资源专家"
                  required
                  asLabel={false}
                  ><DropdownSelect
                    bind:value={profileWorkerExpertIds}
                    options={profiles
                      .filter(
                        (profile) =>
                          profile.id !== selectedProfileId &&
                          profile.status === 'active' &&
                          profileType(profile) === 'Worker' &&
                          Boolean(
                            profile.config?.domain ??
                            profile.config?.resource_kind
                          )
                      )
                      .map((profile) => ({
                        value: profile.id,
                        label: `${profile.name}（${profile.identifier}） · ${profileDomain(profile)}`
                      }))}
                    multiple
                    taggedSelection
                    searchable
                    placeholder="选择资源专家"
                    ariaLabel="可委派资源专家"
                  /></FormField
                >{/if}
            </div>
            <FormField label="专家标签" asLabel={false}
              ><TextInput
                bind:value={profileTags}
                tagged
                tagSeparators={[',']}
                suggestions={expertTagSuggestions}
                placeholder="选择或输入标签，回车确认"
                ariaLabel="专家标签"
              /></FormField
            >
            <div class="expert-editor-grid">
              <FormField label="输入 Schema"
                ><TextArea
                  bind:value={profileInputSchema}
                  rows={7}
                  spellcheck={false}
                /></FormField
              ><FormField label="输出 Schema"
                ><TextArea
                  bind:value={profileOutputSchema}
                  rows={7}
                  spellcheck={false}
                /></FormField
              >
            </div>
          </form>
        </ModalDialog>{/if}
    </aside>{/if}
</section>
