<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Bot,
    ChevronRight,
    Edit3,
    Plus,
    RefreshCw,
    Shield,
    ShieldCheck,
    Users,
    X
  } from 'lucide-svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import FormActions from '../../components/FormActions.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import MarkdownEditor from '../../components/MarkdownEditor.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import SearchInput from '../../components/SearchInput.svelte';
  import Tabs from '../../components/Tabs.svelte';
  import {
    api,
    type Application,
    type ExpertCatalogItem,
    type ExpertGroupCatalogItem,
    type ExpertGroupMember,
    type ExpertGroupVersion,
    type ExpertVersion,
    type Project,
    type Resource,
    type SkillCatalogItem,
    type SkillVersion
  } from '../../lib/api';
  import type { ScopeChoice } from '../../lib/scope';
  import { errorMessage as formatErrorMessage } from '../../lib/errorMessage';

  export let profiles: ExpertCatalogItem[] = [];
  export let projects: Project[] = [];
  export let resources: Resource[] = [];
  export let skills: SkillCatalogItem[] = [];
  export let scopeId = '';
  export let scopeName: (id: string) => string;
  export let expertManageScopes: ScopeChoice[] = [];
  export let expertGroupManageScopes: ScopeChoice[] = [];
  export let onReload: () => void | Promise<void> = () => {};
  export let onNotice: (message: string) => void;
  export let onError: (message: string) => void;

  type PageTab = 'experts' | 'groups';
  let pageTab: PageTab = 'experts';
  let query = '';
  let selectedId = '';
  let selectedVersionId = '';
  let versions: ExpertVersion[] = [];
  let groups: ExpertGroupCatalogItem[] = [];
  let selectedGroupId = '';
  let groupVersions: ExpertGroupVersion[] = [];
  let selectedGroupVersionId = '';
  let applications: Application[] = [];
  let busy = false;
  let editor: 'expert' | 'group' | null = null;
  let editorMode: 'create' | 'version' | 'edit' = 'create';
  let deletion: { kind: 'expert' | 'group'; version: boolean } | null = null;
  let lifecycleError = '';
  let memberVersionIds: Record<string, string> = {};
  let id = '';
  let name = '';
  let description = '';
  let tags = '';
  let instruction = '';
  let capabilities = 'text, tool_calling, stream';
  let allowedTools = '';
  let scopeMode = 'inherit';
  let selectedSkillIds: string[] = [];
  let selectedSkillVersions: Record<string, string> = {};
  let skillVersionsByID: Record<string, SkillVersion[]> = {};
  let selectedProjectIds: string[] = [];
  let selectedApplicationIds: string[] = [];
  let selectedResourceIds: string[] = [];
  let selectedMemberIds: string[] = [];
  let memberResponsibilities: Record<string, string> = {};
  let loadedGroupScope = '';

  $: filteredProfiles = profiles.filter((item) =>
    `${item.name} ${item.id} ${item.description} ${item.tags.join(' ')}`
      .toLowerCase()
      .includes(query.trim().toLowerCase())
  );
  $: filteredGroups = groups.filter((item) =>
    `${item.name} ${item.id} ${item.description} ${item.tags.join(' ')}`
      .toLowerCase()
      .includes(query.trim().toLowerCase())
  );
  $: selectedProfile = profiles.find((item) => item.id === selectedId) ?? null;
  $: selectedVersion =
    versions.find((item) => item.id === selectedVersionId) ?? null;
  $: selectedGroup = groups.find((item) => item.id === selectedGroupId) ?? null;
  $: selectedGroupVersion =
    groupVersions.find((item) => item.id === selectedGroupVersionId) ?? null;
  $: projectOptions = projects.map((item) => ({
    value: item.id,
    label: item.name,
    meta: item.id,
    icon: 'folder'
  }));
  $: applicationOptions = applications.map((item) => ({
    value: item.id,
    label: item.name,
    meta: item.id,
    icon: 'app-window'
  }));
  $: resourceOptions = resources.map((item) => ({
    value: item.id,
    label: item.name,
    meta: item.kind,
    icon: 'box'
  }));
  $: skillOptions = skills.map((item) => ({
    value: item.id,
    label: item.name,
    meta: item.default_version_id ? '已发布版本' : '无默认版本',
    icon: 'sparkles',
    disabled: !item.default_version_id
  }));
  $: expertOptions = profiles
    .filter((item) => item.status === 'active')
    .map((item) => ({
      value: item.id,
      label: item.name,
      meta: item.id,
      icon: 'bot'
    }));
  $: canManageExperts = expertManageScopes.some((item) => item.id === scopeId);
  $: canManageGroups = expertGroupManageScopes.some(
    (item) => item.id === scopeId
  );
  $: canManageSelectedExpert =
    !!selectedProfile &&
    expertManageScopes.some((item) => item.id === selectedProfile.scope_id);
  $: canManageSelectedGroup =
    !!selectedGroup &&
    expertGroupManageScopes.some((item) => item.id === selectedGroup.scope_id);

  onMount(() => {
    void loadApplications();
  });
  $: if (scopeId && scopeId !== loadedGroupScope) {
    loadedGroupScope = scopeId;
    void loadGroups();
  }
  $: if (projects.length) void loadApplications();

  async function loadApplications() {
    const result = await Promise.allSettled(
      projects.map((project) => api.applications(project.id))
    );
    applications = result.flatMap((item) =>
      item.status === 'fulfilled' ? item.value.items : []
    );
  }
  async function loadGroups() {
    if (!scopeId) return;
    try {
      groups = (await api.expertGroups(scopeId)).items;
    } catch (error) {
      onError(describeError(error, '专家组加载失败'));
    }
  }
  function describeError(error: unknown, fallback: string) {
    return formatErrorMessage(error, fallback, {
      forbidden: '当前账号没有执行此操作的权限。',
      unauthorized: '会话已过期，请重新登录。',
      invalidJson: '配置必须是有效的 JSON 对象。'
    });
  }
  function resetEditor() {
    memberVersionIds = {};
    id = '';
    name = '';
    description = '';
    tags = '';
    instruction = '';
    capabilities = 'text, tool_calling, stream';
    allowedTools = '';
    scopeMode = 'inherit';
    selectedSkillIds = [];
    selectedSkillVersions = {};
    selectedProjectIds = [];
    selectedApplicationIds = [];
    selectedResourceIds = [];
    selectedMemberIds = [];
    memberResponsibilities = {};
  }
  function startCreate(kind: 'expert' | 'group') {
    resetEditor();
    editor = kind;
    editorMode = 'create';
  }
  function startVersion(kind: 'expert' | 'group', edit = false) {
    resetEditor();
    editor = kind;
    editorMode = edit ? 'edit' : 'version';
    const config =
      kind === 'expert'
        ? selectedVersion?.config
        : selectedGroupVersion?.config;
    instruction = String(config?.instruction ?? '');
    capabilities = Array.isArray(config?.capabilities)
      ? config.capabilities.join(', ')
      : String(config?.capabilities ?? capabilities);
    allowedTools = Array.isArray(config?.allowed_tools)
      ? config.allowed_tools.join(', ')
      : String(config?.allowed_tools ?? '');
    scopeMode = String(config?.scope_mode ?? 'inherit');
    const bindings = Array.isArray(config?.skill_bindings)
      ? config.skill_bindings
      : [];
    selectedSkillIds = bindings.map((item: any) =>
      String(item.skill_id ?? item)
    );
    selectedSkillVersions = Object.fromEntries(
      bindings.map((item: any) => {
        const skillID = String(item.skill_id ?? item);
        return [
          skillID,
          String(
            item.skill_version_id ??
              skills.find((skill) => skill.id === skillID)
                ?.default_version_id ??
              ''
          )
        ];
      })
    );
    void loadSkillVersions(selectedSkillIds);
    selectedProjectIds = Array.isArray(config?.project_ids)
      ? config.project_ids.map(String)
      : [];
    selectedApplicationIds = Array.isArray(config?.application_ids)
      ? config.application_ids.map(String)
      : [];
    selectedResourceIds = Array.isArray(config?.resource_ids)
      ? config.resource_ids.map(String)
      : [];
    if (kind === 'group') {
      memberVersionIds = Object.fromEntries(
        (selectedGroupVersion?.members ?? []).map((m) => [
          m.expert_id,
          m.expert_version_id
        ])
      );
      selectedMemberIds = (selectedGroupVersion?.members ?? []).map(
        (item) => item.expert_id
      );
      memberResponsibilities = Object.fromEntries(
        (selectedGroupVersion?.members ?? []).map((item) => [
          item.expert_id,
          item.responsibility
        ])
      );
    }
  }
  async function selectExpert(item: ExpertCatalogItem) {
    selectedId = item.id;
    selectedVersionId = '';
    try {
      versions = await api.expertVersions(item.id);
      selectedVersionId =
        versions.find((version) => version.status === 'published')?.id ??
        versions[0]?.id ??
        '';
    } catch (error) {
      onError(describeError(error, '专家版本加载失败'));
    }
  }
  async function selectGroup(item: ExpertGroupCatalogItem) {
    selectedGroupId = item.id;
    selectedGroupVersionId = '';
    try {
      groupVersions = await api.expertGroupVersions(item.id);
      selectedGroupVersionId =
        groupVersions.find((version) => version.status === 'published')?.id ??
        groupVersions[0]?.id ??
        '';
    } catch (error) {
      onError(describeError(error, '专家组版本加载失败'));
    }
  }
  function versionConfig() {
    return {
      version: 1,
      instruction: instruction.trim(),
      capabilities: capabilities
        .split(',')
        .map((item) => item.trim())
        .filter(Boolean),
      allowed_tools: allowedTools
        .split(',')
        .map((item) => item.trim())
        .filter(Boolean),
      scope_mode: scopeMode,
      skill_bindings: selectedSkillIds.map((skillId) => ({
        skill_id: skillId,
        skill_version_id:
          selectedSkillVersions[skillId] ??
          skills.find((item) => item.id === skillId)?.default_version_id ??
          ''
      })),
      project_ids: selectedProjectIds,
      application_ids: selectedApplicationIds,
      resource_ids: selectedResourceIds,
      enabled: true
    };
  }
  function skillVersionOptions(skillID: string) {
    return (skillVersionsByID[skillID] ?? [])
      .filter((version) => version.status === 'published')
      .map((version) => ({
        value: version.id,
        label: `v${version.version}`,
        meta: version.published_at ? '已发布' : '已发布版本'
      }));
  }
  async function loadSkillVersions(skillIDs: string[]) {
    const missing = skillIDs.filter((skillID) => !skillVersionsByID[skillID]);
    if (!missing.length) return;
    const results = await Promise.allSettled(
      missing.map((skillID) => api.skillVersions(skillID))
    );
    const next = { ...skillVersionsByID };
    for (const [index, result] of results.entries()) {
      if (result.status === 'fulfilled') next[missing[index]] = result.value;
    }
    skillVersionsByID = next;
    selectedSkillVersions = Object.fromEntries(
      selectedSkillIds.map((skillID) => [
        skillID,
        selectedSkillVersions[skillID] ??
          skills.find((skill) => skill.id === skillID)?.default_version_id ??
          skillVersionOptions(skillID)[0]?.value ??
          ''
      ])
    );
  }
  function updateSelectedSkills(value: string | string[]) {
    selectedSkillIds = (Array.isArray(value) ? value : [value]).filter(Boolean);
    selectedSkillVersions = Object.fromEntries(
      selectedSkillIds.map((skillID) => [
        skillID,
        selectedSkillVersions[skillID] ??
          skills.find((skill) => skill.id === skillID)?.default_version_id ??
          ''
      ])
    );
    void loadSkillVersions(selectedSkillIds).catch((error) =>
      onError(describeError(error, '技能版本加载失败'))
    );
  }
  function updateSelectedSkillVersion(skillID: string, versionID: string) {
    selectedSkillVersions = { ...selectedSkillVersions, [skillID]: versionID };
  }
  async function groupMembers() {
    const members: ExpertGroupMember[] = [];
    for (const [position, expertId] of selectedMemberIds.entries()) {
      const versions = await api.expertVersions(expertId);
      const version =
        versions.find((item) => item.id === memberVersionIds[expertId]) ??
        versions.find((item) => item.status === 'published');
      if (version)
        members.push({
          position,
          expert_id: expertId,
          expert_version_id: version.id,
          responsibility: memberResponsibilities[expertId]?.trim() || '参与分析'
        });
    }
    return members;
  }
  async function saveEditor() {
    if (!scopeId || !instruction.trim()) return;
    busy = true;
    onError('');
    try {
      if (editor === 'expert' && editorMode === 'create') {
        const item = await api.createExpert({
          scope_id: scopeId,
          id: id.trim(),
          name: name.trim(),
          description: description.trim(),
          tags: tags
            .split(',')
            .map((item) => item.trim())
            .filter(Boolean),
          config: versionConfig(),
          status: 'active'
        });
        editor = null;
        await onReload();
        await selectExpert(item);
        onNotice(`专家“${item.name}”已创建`);
      } else if (editor === 'expert') {
        const version =
          editorMode === 'edit'
            ? await api.updateExpertVersion(
                selectedId,
                selectedVersionId,
                versionConfig()
              )
            : await api.createExpertVersion(selectedId, versionConfig());
        editor = null;
        await selectExpert(selectedProfile!);
        selectedVersionId = version.id;
        onNotice(
          editorMode === 'edit' ? '专家版本已保存' : '专家版本草稿已创建'
        );
      } else if (editor === 'group' && editorMode === 'create') {
        const group = await api.createExpertGroup({
          scope_id: scopeId,
          id: id.trim(),
          name: name.trim(),
          description: description.trim(),
          tags: tags
            .split(',')
            .map((item) => item.trim())
            .filter(Boolean),
          config: {
            instruction: instruction.trim(),
            scope_mode: scopeMode,
            project_ids: selectedProjectIds,
            application_ids: selectedApplicationIds,
            resource_ids: selectedResourceIds,
            enabled: true
          },
          status: 'active'
        });
        const version = await api.createExpertGroupVersion(
          group.id,
          {
            instruction: instruction.trim(),
            scope_mode: scopeMode,
            project_ids: selectedProjectIds,
            application_ids: selectedApplicationIds,
            resource_ids: selectedResourceIds,
            enabled: true
          },
          await groupMembers()
        );
        editor = null;
        await loadGroups();
        await selectGroup(group);
        selectedGroupVersionId = version.id;
        onNotice(`专家组“${group.name}”已创建`);
      } else if (editor === 'group') {
        const config = {
          instruction: instruction.trim(),
          scope_mode: scopeMode,
          project_ids: selectedProjectIds,
          application_ids: selectedApplicationIds,
          resource_ids: selectedResourceIds,
          enabled: true
        };
        const members = await groupMembers();
        const version =
          editorMode === 'edit'
            ? await api.updateExpertGroupVersion(
                selectedGroupId,
                selectedGroupVersionId,
                config,
                members
              )
            : await api.createExpertGroupVersion(
                selectedGroupId,
                config,
                members
              );
        editor = null;
        await selectGroup(selectedGroup!);
        selectedGroupVersionId = version.id;
        onNotice(
          editorMode === 'edit' ? '专家组版本已保存' : '专家组版本草稿已创建'
        );
      }
    } catch (error) {
      onError(
        describeError(
          error,
          editor === 'group' ? '保存专家组失败' : '保存专家失败'
        )
      );
    } finally {
      busy = false;
    }
  }
  async function publishExpert() {
    if (!selectedId || !selectedVersionId) return;
    busy = true;
    try {
      await api.publishExpertVersion(selectedId, selectedVersionId);
      await selectExpert(selectedProfile!);
      onNotice('专家版本已发布');
    } catch (error) {
      onError(describeError(error, '发布专家版本失败'));
    } finally {
      busy = false;
    }
  }
  async function editVersion(kind: 'expert' | 'group') {
    try {
      const refs = await api.capabilityReferences(
        kind === 'expert' ? 'experts' : 'expert-groups',
        kind === 'expert' ? selectedId : selectedGroupId,
        kind === 'expert' ? selectedVersionId : selectedGroupVersionId
      );
      if (refs.length)
        throw new Error(
          `版本被引用：${refs.map((r) => r.name).join('、')}。请创建新版本。`
        );
      startVersion(kind, true);
    } catch (error) {
      onError(describeError(error, '无法编辑版本'));
    }
  }
  async function deleteSelected() {
    if (!deletion || busy) return;
    busy = true;
    lifecycleError = '';
    try {
      const kind = deletion.kind === 'expert' ? 'experts' : 'expert-groups';
      const id = deletion.kind === 'expert' ? selectedId : selectedGroupId;
      const versionId = deletion.version
        ? deletion.kind === 'expert'
          ? selectedVersionId
          : selectedGroupVersionId
        : '';
      const refs = await api.capabilityReferences(kind, id, versionId);
      if (refs.length)
        throw new Error(
          `无法删除，仍被引用：${refs.map((r) => r.name).join('、')}`
        );
      await api.deleteCapability(kind, id, versionId);
      if (deletion.kind === 'expert') {
        if (deletion.version) await selectExpert(selectedProfile!);
        else {
          selectedId = '';
          versions = [];
        }
        await onReload();
      } else {
        if (deletion.version) await selectGroup(selectedGroup!);
        else {
          selectedGroupId = '';
          groupVersions = [];
        }
        await loadGroups();
      }
      deletion = null;
      onNotice('已删除。');
    } catch (error) {
      lifecycleError = describeError(error, '删除失败');
    } finally {
      busy = false;
    }
  }
  async function publishGroup() {
    if (!selectedGroupId || !selectedGroupVersionId) return;
    busy = true;
    try {
      await api.publishExpertGroupVersion(
        selectedGroupId,
        selectedGroupVersionId
      );
      await selectGroup(selectedGroup!);
      onNotice('专家组版本已发布');
    } catch (error) {
      onError(describeError(error, '专家组版本发布失败'));
    } finally {
      busy = false;
    }
  }
  async function refresh() {
    await onReload();
    await loadGroups();
    await loadApplications();
  }
</script>

<section class="expert-page">
  <header class="expert-page-header">
    <div>
      <div class="expert-title">
        <Shield size={21} />
        <h1>专家库</h1>
      </div>
      <p>
        专家负责专项判断，专家组负责协调多个专家；每次执行固定使用已发布版本。
      </p>
    </div>
    <div class="expert-header-actions">
      <button class="secondary" type="button" on:click={refresh}
        ><RefreshCw size={15} />刷新</button
      >{#if pageTab === 'experts' ? canManageExperts : canManageGroups}<button
          class="primary"
          type="button"
          on:click={() =>
            startCreate(pageTab === 'experts' ? 'expert' : 'group')}
          ><Plus size={16} />新增{pageTab === 'experts'
            ? '专家'
            : '专家组'}</button
        >{/if}
    </div>
  </header>
  <div class="expert-tabs">
    <Tabs
      value={pageTab}
      ariaLabel="专家目录"
      items={[
        { value: 'experts', label: '专家', count: profiles.length },
        { value: 'groups', label: '专家组', count: groups.length }
      ]}
      onChange={(value) => {
        pageTab = value as PageTab;
        selectedId = '';
        selectedGroupId = '';
      }}
    />
  </div>
  <div class="expert-toolbar">
    <SearchInput
      bind:value={query}
      width="min(320px, 100%)"
      height="36px"
      placeholder={pageTab === 'experts'
        ? '搜索专家名称 / ID / 说明'
        : '搜索专家组名称 / ID / 说明'}
      ariaLabel="搜索专家目录"
    /><span class="expert-toolbar-count"
      >{pageTab === 'experts' ? filteredProfiles.length : filteredGroups.length} 项</span
    >
  </div>
  {#if pageTab === 'experts'}<div class="expert-card-grid">
      {#each filteredProfiles as profile}
        <button
          class="expert-card"
          class:selected={profile.id === selectedId}
          type="button"
          on:click={() => selectExpert(profile)}
          ><div class="expert-card-heading">
            <Bot size={17} />
            <div>
              <strong>{profile.name}</strong><small>{profile.id}</small>
            </div>
            <span class="source-tag"
              >{profile.source === 'built-in' ? '内置 · 只读' : '自定义'}</span
            >
          </div>
          <p>{profile.description || '未填写说明'}</p>
          {#if profile.tags.length}<div class="expert-card-tags">
              {#each profile.tags.slice(0, 2) as tag}<span>{tag}</span>{/each}
              {#if profile.tags.length > 2}<span
                  >+{profile.tags.length - 2}</span
                >{/if}
            </div>{/if}
          <div class="expert-card-meta">
            <span
              >{profile.status === 'active' ? '已启用' : profile.status}</span
            ><span title={scopeName(profile.scope_id)}
              >{scopeName(profile.scope_id)}</span
            >
          </div></button
        >{:else}<div class="expert-empty">没有匹配的专家。</div>{/each}
    </div>
  {:else}<div class="expert-card-grid">
      {#each filteredGroups as group}
        <button
          class="expert-card"
          class:selected={group.id === selectedGroupId}
          type="button"
          on:click={() => selectGroup(group)}
          ><div class="expert-card-heading">
            <Users size={17} />
            <div>
              <strong>{group.name}</strong><small>{group.id}</small>
            </div>
            <span class="source-tag"
              >{group.source === 'built-in' ? '内置 · 只读' : '自定义'}</span
            >
          </div>
          <p>{group.description || '未填写说明'}</p>
          {#if group.tags.length}<div class="expert-card-tags">
              {#each group.tags.slice(0, 2) as tag}<span>{tag}</span>{/each}
              {#if group.tags.length > 2}<span>+{group.tags.length - 2}</span
                >{/if}
            </div>{/if}
          <div class="expert-card-meta">
            <span>{group.status === 'active' ? '已启用' : group.status}</span
            ><span title={scopeName(group.scope_id)}
              >{scopeName(group.scope_id)}</span
            >
          </div></button
        >{:else}<div class="expert-empty">没有匹配的专家组。</div>{/each}
    </div>{/if}
  {#if selectedProfile}<aside class="expert-detail-panel">
      <div class="expert-detail-header">
        <div>
          <small>专家</small>
          <h2>{selectedProfile.name}</h2>
          <span
            >{selectedProfile.source === 'built-in'
              ? '平台内置，只读'
              : scopeName(selectedProfile.scope_id)}</span
          >
        </div>
        <button
          class="icon-button"
          type="button"
          aria-label="关闭"
          on:click={() => (selectedId = '')}><X size={17} /></button
        >
      </div>
      <div class="expert-detail-scroll">
        <section>
          <h3>说明</h3>
          <p>{selectedProfile.description || '暂无说明。'}</p>
        </section>
        <section>
          <h3>当前版本</h3>
          {#if selectedVersion}<div class="version-row">
              <strong>v{selectedVersion.version}</strong><span
                >{selectedVersion.status}</span
              >
            </div>
            <p>
              {String(selectedVersion.config.instruction ?? '暂无指令。')}
            </p>{:else}<p>暂无版本。</p>{/if}
        </section>
        <section>
          <h3>能力与边界</h3>
          <pre>{JSON.stringify(
              {
                skills: selectedVersion?.config.skill_bindings ?? [],
                projects: selectedVersion?.config.project_ids ?? [],
                applications: selectedVersion?.config.application_ids ?? [],
                resources: selectedVersion?.config.resource_ids ?? [],
                tools: selectedVersion?.config.allowed_tools ?? []
              },
              null,
              2
            )}</pre>
        </section>
        <section>
          <h3>版本历史</h3>
          {#each versions as version}<button
              class="version-option"
              class:selected={version.id === selectedVersionId}
              type="button"
              on:click={() => (selectedVersionId = version.id)}
              ><span>v{version.version} · {version.status}</span><ChevronRight
                size={14}
              /></button
            >{/each}
        </section>
      </div>
      {#if canManageSelectedExpert}<FormActions className="expert-detail-footer"
          ><button
            class="secondary"
            disabled={busy ||
              !selectedVersionId ||
              selectedProfile.source === 'built-in'}
            on:click={() => editVersion('expert')}>编辑版本</button
          ><button
            class="secondary"
            disabled={busy ||
              !selectedVersionId ||
              selectedProfile.source === 'built-in'}
            on:click={() => {
              lifecycleError = '';
              deletion = { kind: 'expert', version: true };
            }}>删除版本</button
          ><button
            class="secondary"
            disabled={busy || selectedProfile.source === 'built-in'}
            on:click={() => {
              lifecycleError = '';
              deletion = { kind: 'expert', version: false };
            }}>删除专家</button
          ><button
            class="secondary"
            type="button"
            disabled={selectedProfile.source === 'built-in' ||
              busy ||
              !selectedVersionId ||
              selectedVersion?.status === 'published'}
            on:click={publishExpert}><ShieldCheck size={14} />发布</button
          ><button
            class="primary"
            type="button"
            disabled={selectedProfile.source === 'built-in'}
            on:click={() => startVersion('expert')}
            ><Edit3 size={14} />新版本</button
          ></FormActions
        >{/if}
    </aside>{/if}
  {#if selectedGroup}<aside class="expert-detail-panel">
      <div class="expert-detail-header">
        <div>
          <small>专家组</small>
          <h2>{selectedGroup.name}</h2>
          <span
            >{selectedGroup.source === 'built-in'
              ? '平台内置，只读'
              : scopeName(selectedGroup.scope_id)}</span
          >
        </div>
        <button
          class="icon-button"
          type="button"
          aria-label="关闭"
          on:click={() => (selectedGroupId = '')}><X size={17} /></button
        >
      </div>
      <div class="expert-detail-scroll">
        <section>
          <h3>说明</h3>
          <p>{selectedGroup.description || '暂无说明。'}</p>
        </section>
        <section>
          <h3>当前版本</h3>
          {#if selectedGroupVersion}<div class="version-row">
              <strong>v{selectedGroupVersion.version}</strong><span
                >{selectedGroupVersion.status}</span
              >
            </div>
            <p>
              {String(selectedGroupVersion.config.instruction ?? '暂无指令。')}
            </p>
            <div class="member-list">
              {#each selectedGroupVersion.members as member}<div>
                  <strong
                    >{profiles.find((item) => item.id === member.expert_id)
                      ?.name ?? member.expert_id}</strong
                  ><span>{member.responsibility}</span>
                </div>{/each}
            </div>{:else}<p>暂无版本。</p>{/if}
        </section>
        <section>
          <h3>版本历史</h3>
          {#each groupVersions as version}<button
              class="version-option"
              class:selected={version.id === selectedGroupVersionId}
              type="button"
              on:click={() => (selectedGroupVersionId = version.id)}
              ><span>v{version.version} · {version.status}</span><ChevronRight
                size={14}
              /></button
            >{/each}
        </section>
      </div>
      {#if canManageSelectedGroup}<FormActions className="expert-detail-footer"
          ><button
            class="secondary"
            disabled={busy ||
              !selectedGroupVersionId ||
              selectedGroup.source === 'built-in'}
            on:click={() => editVersion('group')}>编辑版本</button
          ><button
            class="secondary"
            disabled={busy ||
              !selectedGroupVersionId ||
              selectedGroup.source === 'built-in'}
            on:click={() => {
              lifecycleError = '';
              deletion = { kind: 'group', version: true };
            }}>删除版本</button
          ><button
            class="secondary"
            disabled={busy || selectedGroup.source === 'built-in'}
            on:click={() => {
              lifecycleError = '';
              deletion = { kind: 'group', version: false };
            }}>删除专家组</button
          ><button
            class="secondary"
            type="button"
            disabled={busy ||
              !selectedGroupVersionId ||
              selectedGroupVersion?.status === 'published'}
            on:click={publishGroup}><ShieldCheck size={14} />发布</button
          ><button
            class="primary"
            type="button"
            disabled={selectedGroup.source === 'built-in'}
            on:click={() => startVersion('group')}
            ><Edit3 size={14} />新版本</button
          ></FormActions
        >{/if}
    </aside>{/if}
  {#if editor}<ModalDialog
      title={editorMode === 'create'
        ? `新增${editor === 'expert' ? '专家' : '专家组'}`
        : `${editorMode === 'edit' ? '编辑' : '新增'}${editor === 'expert' ? '专家' : '专家组'}版本`}
      description={editorMode === 'create'
        ? '创建后通过版本草稿发布可用配置。'
        : editorMode === 'edit'
          ? '直接保存当前未引用版本；已有执行或配置引用时不可修改。'
          : '编辑内容会生成新的草稿版本。'}
      confirmLabel="保存"
      confirmForm="expert-editor-form"
      {busy}
      confirmDisabled={!instruction.trim() ||
        (editorMode === 'create' && (!id.trim() || !name.trim())) ||
        (editor === 'group' && selectedMemberIds.length === 0)}
      onCancel={() => (editor = null)}
      ><form
        id="expert-editor-form"
        class="expert-editor-form"
        on:submit|preventDefault={saveEditor}
      >
        {#if editorMode === 'create'}<div class="expert-editor-grid">
            <FormField label="ID" required
              ><TextInput
                bind:value={id}
                required
                placeholder="如 project-diagnosis"
              /></FormField
            ><FormField label="名称" required
              ><TextInput
                bind:value={name}
                required
                placeholder={editor === 'expert'
                  ? '如项目诊断专家'
                  : '如项目诊断专家组'}
              /></FormField
            >
          </div>
          <FormField label="说明"
            ><TextArea bind:value={description} rows={3} /></FormField
          ><FormField label="标签"
            ><TextInput bind:value={tags} placeholder="用逗号分隔" /></FormField
          >{/if}<FormField label="指令" required asLabel={false}
          ><MarkdownEditor
            bind:value={instruction}
            rows={8}
            required
            placeholder="描述该专家或专家组如何判断、取证和输出。"
          /></FormField
        ><FormField label="范围模式" asLabel={false}
          ><DropdownSelect
            bind:value={scopeMode}
            options={[
              { value: 'inherit', label: '继承当前范围' },
              { value: 'selected', label: '仅使用所选对象' }
            ]}
          /></FormField
        >{#if editor === 'expert'}<FormField label="允许工具"
            ><TextInput
              bind:value={allowedTools}
              placeholder="可选，用逗号分隔工具名"
            /></FormField
          ><FormField label="技能版本" asLabel={false}
            ><DropdownSelect
              bind:value={selectedSkillIds}
              options={skillOptions}
              multiple
              taggedSelection
              searchable
              showIcons
              placeholder="选择已发布技能"
              on:change={(event) => updateSelectedSkills(event.detail)}
            /></FormField
          >
          {#each selectedSkillIds as skillId}<FormField
              label={`${skills.find((skill) => skill.id === skillId)?.name ?? skillId} 版本`}
              asLabel={false}
              ><DropdownSelect
                value={selectedSkillVersions[skillId] ?? ''}
                options={skillVersionOptions(skillId)}
                placeholder="选择已发布版本"
                on:change={(event) =>
                  updateSelectedSkillVersion(skillId, String(event.detail))}
              /></FormField
            >{/each}
          <div class="expert-editor-grid">
            <FormField label="项目" asLabel={false}
              ><DropdownSelect
                bind:value={selectedProjectIds}
                options={projectOptions}
                multiple
                taggedSelection
                searchable
                showIcons
                placeholder="选择项目"
              /></FormField
            ><FormField label="应用" asLabel={false}
              ><DropdownSelect
                bind:value={selectedApplicationIds}
                options={applicationOptions}
                multiple
                taggedSelection
                searchable
                showIcons
                placeholder="选择应用"
              /></FormField
            >
          </div>
          <FormField label="资源" asLabel={false}
            ><DropdownSelect
              bind:value={selectedResourceIds}
              options={resourceOptions}
              multiple
              taggedSelection
              searchable
              showIcons
              placeholder="选择资源"
            /></FormField
          >{:else}<div class="expert-editor-grid">
            <FormField label="项目" asLabel={false}
              ><DropdownSelect
                bind:value={selectedProjectIds}
                options={projectOptions}
                multiple
                taggedSelection
                searchable
                showIcons
                placeholder="选择项目"
              /></FormField
            ><FormField label="应用" asLabel={false}
              ><DropdownSelect
                bind:value={selectedApplicationIds}
                options={applicationOptions}
                multiple
                taggedSelection
                searchable
                showIcons
                placeholder="选择应用"
              /></FormField
            >
          </div>
          <FormField label="资源" asLabel={false}
            ><DropdownSelect
              bind:value={selectedResourceIds}
              options={resourceOptions}
              multiple
              taggedSelection
              searchable
              showIcons
              placeholder="选择资源"
            /></FormField
          ><FormField label="成员专家" asLabel={false}
            ><DropdownSelect
              bind:value={selectedMemberIds}
              options={expertOptions}
              multiple
              taggedSelection
              searchable
              showIcons
              placeholder="选择专家"
            /></FormField
          >{#each selectedMemberIds as memberId}<FormField
              label={profiles.find((item) => item.id === memberId)?.name ??
                memberId}
              ><TextInput
                value={memberResponsibilities[memberId] ?? ''}
                on:input={(event) =>
                  (memberResponsibilities = {
                    ...memberResponsibilities,
                    [memberId]: (event.currentTarget as HTMLInputElement).value
                  })}
                placeholder="成员职责"
              /></FormField
            >{/each}{/if}
      </form></ModalDialog
    >{/if}
</section>
{#if deletion}<ModalDialog
    title={deletion.version ? '删除版本' : '删除对象'}
    message={lifecycleError}
    {busy}
    confirmLabel="删除"
    confirmVariant="danger"
    onConfirm={deleteSelected}
    onCancel={() => (deletion = null)}
    ><p>
      仅可删除没有配置引用和执行引用的版本或对象。已复制出的独立对象不受影响。
    </p></ModalDialog
  >{/if}
