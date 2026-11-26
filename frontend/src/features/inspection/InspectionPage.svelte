<script lang="ts">
  import { onDestroy } from 'svelte';
  import MarkdownEditor from '../../components/MarkdownEditor.svelte';
  import ModalDialog from '../../components/ModalDialog.svelte';
  import EmptyState from '../../components/EmptyState.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import {
    api,
    type Application,
    type ExpertCatalogItem,
    type ExpertGroupCatalogItem,
    type InspectionRun,
    type InspectionTask,
    type NotificationChannel,
    type Resource,
    type SkillCatalogItem
  } from '../../lib/api';
  import { errorMessage as formatErrorMessage } from '../../lib/errorMessage';
  import { renderDiagnosisMarkdown } from '../diagnosis/diagnosisMarkdown';

  export let scopeId = '';
  export let executableTargets: Resource[] = [];
  export let experts: ExpertCatalogItem[] = [];
  export let expertGroups: ExpertGroupCatalogItem[] = [];
  export let skills: SkillCatalogItem[] = [];
  export let scopeName: (id: string) => string;
  export let onNotice: (message: string) => void;
  export let onError: (message: string) => void;

  let tasks: InspectionTask[] = [];
  let runs: InspectionRun[] = [];
  let applications: Application[] = [];
  let channels: NotificationChannel[] = [];
  let name = '';
  let description = '';
  let cron = '0 * * * *';
  let timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  let targetIds: string[] = [];
  let applicationIds: string[] = [];
  let expertId = '';
  let expertGroupId = '';
  let skillId = '';
  let labels = '{}';
  let notificationMode: 'none' | 'always' | 'by_instruction' = 'none';
  let notificationChannelIds: string[] = [];
  let timeoutSeconds = 120;
  let retries = 1;
  let maxToolCalls = 12;
  let maxTokens = 20000;
  let busy = false;
  let editingId = '';
  let editingTask: InspectionTask | undefined;
  let deletingTask: InspectionTask | null = null;
  let deleteError = '';
  let poll: ReturnType<typeof setInterval> | undefined;
  onDestroy(() => clearInterval(poll));
  $: if (
    runs.some((run) => run.status === 'queued' || run.status === 'running')
  ) {
    if (!poll) poll = setInterval(() => void load(), 3000);
  } else {
    clearInterval(poll);
    poll = undefined;
  }
  const descriptionTemplate = `## 业务目标
了解所选对象当前的运行状态，生成一份有证据支撑的状态报告。

## 调查重点
根据对象类型选择可用只读工具，检查可用性、负载、容量、错误及近期变化；数据库可按需要执行只读查询。优先调查与业务目标相关的事项，不必机械遍历所有工具。

## 判断口径
以实际采集结果和已知业务约束判断；没有明确阈值时不要自造阈值或将猜测当成故障。区分已核实、推测和未覆盖；权限不足或工具失败需说明原因。

## 报告格式
使用中文 Markdown：先给状态摘要，再用表格或列表列出关键指标、证据与采集时间，最后列出异常、未覆盖项和建议。仅需状态汇报时，不必强行寻找故障。

## 通知条件
仅在发现有证据支撑、需要人工关注的异常时通知；状态正常或仅有未核实推测时不通知。使用平台配置的通知渠道，不自行调用其他发送工具。`;
  let loadedScopeId = '';
  let loading = false;

  $: expertOptions = experts
    .filter((item) => item.status === 'active')
    .map((item) => ({
      value: item.id,
      label: item.name,
      description: scopeName(item.scope_id)
    }));
  $: expertGroupOptions = expertGroups
    .filter((item) => item.status === 'active')
    .map((item) => ({
      value: item.id,
      label: item.name,
      description: scopeName(item.scope_id)
    }));
  $: skillOptions = skills
    .filter((item) => item.default_version_id)
    .map((item) => ({
      value: item.id,
      label: item.name,
      description: item.description
    }));
  $: if (scopeId && scopeId !== loadedScopeId) {
    loadedScopeId = scopeId;
    resetEditor();
    tasks = [];
    runs = [];
    void load(scopeId);
  }

  function describeError(error: unknown, fallback: string) {
    return formatErrorMessage(error, fallback, {
      forbidden: '当前账号没有执行此操作的权限。',
      unauthorized: '会话已过期，请重新登录。',
      invalidJson: '标签选择器必须是 JSON 对象。'
    });
  }
  function toggle(values: string[], value: string) {
    return values.includes(value)
      ? values.filter((item) => item !== value)
      : [...values, value];
  }
  function statusLabel(status: string) {
    return (
      (
        {
          draft: '草稿',
          active: '启用',
          disabled: '停用',
          queued: '待执行',
          running: '执行中',
          succeeded: '已完成',
          failed: '失败',
          cancelled: '已取消'
        } as Record<string, string>
      )[status] ?? status
    );
  }

  async function load(targetScopeId = scopeId) {
    if (loading) return;
    loading = true;
    try {
      const [nextTasks, nextRuns, nextApplications, nextChannels] =
        await Promise.all([
          api.inspectionTasks(targetScopeId),
          api.inspectionRuns(targetScopeId),
          api.inspectionApplications(targetScopeId),
          api.notificationChannels(targetScopeId)
        ]);
      if (targetScopeId !== scopeId) return;
      tasks = nextTasks;
      runs = nextRuns;
      applications = nextApplications;
      channels = nextChannels.filter((channel) => channel.status === 'active');
    } catch (error) {
      if (targetScopeId === scopeId)
        onError(describeError(error, '巡检数据加载失败'));
    } finally {
      loading = false;
      if (targetScopeId !== scopeId) void load(scopeId);
    }
  }

  function editTask(task: InspectionTask) {
    editingTask = task;
    editingId = task.id;
    name = task.name;
    description = task.description ?? '';
    cron = task.cron;
    timezone = task.timezone;
    targetIds = [...task.target_resource_ids];
    applicationIds = [...task.target_application_ids];
    labels = JSON.stringify(task.target_labels ?? {});
    skillId = task.skill_id ?? '';
    expertId = task.expert_id ?? '';
    expertGroupId = task.expert_group_id ?? '';
    notificationMode = task.notification_mode;
    notificationChannelIds = [...(task.notification_channel_ids ?? [])];
    timeoutSeconds = task.timeout_seconds ?? task.timeout / 1e9;
    retries = task.retries;
    maxToolCalls = task.max_tool_calls;
    maxTokens = task.max_tokens;
  }
  function resetEditor() {
    editingId = '';
    editingTask = undefined;
    name = '';
    description = '';
    targetIds = [];
    applicationIds = [];
    labels = '{}';
    skillId = '';
    expertId = '';
    expertGroupId = '';
    notificationChannelIds = [];
    notificationMode = 'none';
  }
  async function createTask(status = 'active', debug = false) {
    busy = true;
    onError('');
    const submittedScope = scopeId;
    try {
      const body = {
        scope_id: scopeId,
        status,
        name,
        description: description || undefined,
        cron,
        timezone,
        target_resource_ids: targetIds,
        target_application_ids: applicationIds,
        target_labels: JSON.parse(labels),
        expert_id: expertId || undefined,
        expert_group_id: expertGroupId || undefined,
        skill_id: skillId || undefined,
        skill_version_id:
          editingTask?.skill_id === skillId
            ? editingTask.skill_version_id
            : undefined,
        expert_version_id:
          editingTask?.expert_id === expertId
            ? editingTask.expert_version_id
            : undefined,
        expert_group_version_id:
          editingTask?.expert_group_id === expertGroupId
            ? editingTask.expert_group_version_id
            : undefined,
        notification_mode: notificationMode,
        notification_channel_ids: notificationChannelIds,
        timeout_seconds: timeoutSeconds,
        retries,
        max_tool_calls: maxToolCalls,
        max_tokens: maxTokens
      };
      if (debug) {
        await api.debugInspectionTask(body);
        onNotice('已按当前表单启动调试，不保存任务、不发送通知。');
      } else {
        const created = editingId
          ? await api.updateInspectionTask(editingId, body)
          : await api.createInspectionTask(body);
        if (submittedScope !== scopeId) return;
        tasks = [created, ...tasks.filter((task) => task.id !== created.id)];
        resetEditor();
        onNotice(status === 'draft' ? '草稿已保存。' : '巡检任务已保存。');
        return;
      }
      await load();
    } catch (error) {
      onError(describeError(error, '创建巡检任务失败'));
    } finally {
      busy = false;
    }
  }
  async function runTask(task: InspectionTask) {
    busy = true;
    try {
      await api.startInspectionRun(task.id, scopeId);
      onNotice('已创建手动巡检运行。');
      await load();
    } catch (error) {
      onError(describeError(error, '创建巡检运行失败'));
    } finally {
      busy = false;
    }
  }
  async function setStatus(task: InspectionTask) {
    busy = true;
    try {
      const status = task.status === 'active' ? 'disabled' : 'active';
      await api.setInspectionTaskStatus(task.id, scopeId, status);
      await load();
      onNotice(status === 'active' ? '已启用巡检任务。' : '已停用巡检任务。');
    } catch (error) {
      onError(describeError(error, '更新巡检任务失败'));
    } finally {
      busy = false;
    }
  }
  async function deleteTask() {
    if (!deletingTask || busy) return;
    busy = true;
    deleteError = '';
    try {
      await api.deleteInspectionTask(deletingTask.id, scopeId);
      if (editingId === deletingTask.id) resetEditor();
      deletingTask = null;
      await load();
      onNotice('巡检任务已删除，历史报告保留。');
    } catch (error) {
      deleteError = describeError(error, '删除巡检任务失败');
    } finally {
      busy = false;
    }
  }
</script>

{#if deletingTask}<ModalDialog
    title="删除巡检任务"
    message={deleteError}
    {busy}
    confirmLabel="删除"
    confirmVariant="danger"
    onConfirm={deleteTask}
    onCancel={() => (deletingTask = null)}
    ><p>
      删除“{deletingTask.name}”后停止调度，取消尚未开始的执行；已运行的执行继续完成，历史报告和执行配置保留。
    </p></ModalDialog
  >{/if}

<section class="content-grid">
  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">TASK</p>
        <h2>{editingId ? '编辑巡检任务' : '新增巡检任务'}</h2>
      </div>
    </div>
    <form class="stack-form" on:submit|preventDefault={() => createTask()}>
      <div class="form-grid">
        <FormField label="名称" required
          ><TextInput bind:value={name} required maxlength={200} /></FormField
        >
        <FormField label="Cron" required
          ><TextInput bind:value={cron} required /></FormField
        >
        <FormField label="时区" required
          ><TextInput bind:value={timezone} required /></FormField
        >
        <FormField label="通知方式"
          ><DropdownSelect
            bind:value={notificationMode}
            options={[
              { value: 'none', label: '不通知' },
              { value: 'always', label: '每次发送' },
              { value: 'by_instruction', label: '按任务描述' }
            ]}
            ariaLabel="通知方式"
          /></FormField
        >
      </div>
      {#if notificationMode !== 'none'}<fieldset>
          <legend>通知渠道</legend>
          <div class="check-grid">
            {#each channels as channel}<label class="check-row"
                ><input
                  type="checkbox"
                  checked={notificationChannelIds.includes(channel.id)}
                  on:change={() =>
                    (notificationChannelIds = toggle(
                      notificationChannelIds,
                      channel.id
                    ))}
                />{channel.name} · {channel.kind}</label
              >{:else}<p class="muted">当前范围没有可用通知渠道。</p>{/each}
          </div>
        </fieldset>{/if}
      <FormField label="任务描述（可选，优先于技能与专家）" asLabel={false}
        ><MarkdownEditor
          rows={10}
          bind:value={description}
          ariaLabel="任务描述"
          disabled={busy}
        /></FormField
      >
      <button
        type="button"
        class="quiet-button"
        disabled={busy}
        on:click={() =>
          (description = description
            ? `${description}\n\n${descriptionTemplate}`
            : descriptionTemplate)}>插入任务描述模板</button
      >
      <p class="muted">
        任务描述、技能、专家或专家组至少选择一项。任务描述存在时，优先约束巡检目标、判断口径、报告格式和通知条件。
      </p>
      <fieldset>
        <legend>目标资源</legend>
        <div class="check-grid">
          {#each executableTargets as target}<label class="check-row"
              ><input
                type="checkbox"
                checked={targetIds.includes(target.id)}
                on:change={() => (targetIds = toggle(targetIds, target.id))}
              />{target.name} · {target.kind}</label
            >{/each}
        </div>
      </fieldset>
      <fieldset>
        <legend>目标应用</legend>
        <div class="check-grid">
          {#each applications as app}<label class="check-row"
              ><input
                type="checkbox"
                checked={applicationIds.includes(app.id)}
                on:change={() =>
                  (applicationIds = toggle(applicationIds, app.id))}
              />{app.name} · {app.runtime_kind}</label
            >{:else}<p class="muted">当前范围没有可巡检的应用。</p>{/each}
        </div>
      </fieldset>
      <FormField label="标签选择器（JSON 对象）"
        ><TextArea
          rows={2}
          bind:value={labels}
          ariaLabel="标签选择器"
        /></FormField
      >
      <div class="form-grid">
        <FormField label="技能（可选）"
          ><DropdownSelect
            bind:value={skillId}
            options={skillOptions}
            placeholder="补充调查能力"
            ariaLabel="巡检技能"
          /></FormField
        >
        <FormField label="专家（可选）"
          ><DropdownSelect
            bind:value={expertId}
            on:change={() => (expertGroupId = '')}
            options={expertOptions}
            placeholder="选择专精专家"
            ariaLabel="巡检专家"
          /></FormField
        >
        <FormField label="专家组（可选）"
          ><DropdownSelect
            bind:value={expertGroupId}
            on:change={() => (expertId = '')}
            options={expertGroupOptions}
            placeholder="选择专家组"
            ariaLabel="巡检专家组"
          /></FormField
        >
      </div>
      <details>
        <summary>高级设置</summary>
        <div class="form-grid advanced-fields">
          <FormField label="超时（秒）"
            ><TextInput
              type="number"
              min="1"
              max="3600"
              bind:value={timeoutSeconds}
            /></FormField
          ><FormField label="重试次数"
            ><TextInput
              type="number"
              min="0"
              max="10"
              bind:value={retries}
            /></FormField
          ><FormField label="工具预算"
            ><TextInput
              type="number"
              min="1"
              max="100"
              bind:value={maxToolCalls}
            /></FormField
          ><FormField label="Token 预算"
            ><TextInput
              type="number"
              min="1"
              max="200000"
              bind:value={maxTokens}
            /></FormField
          >
        </div>
      </details>
      <button
        class="primary"
        disabled={busy ||
          !name ||
          (targetIds.length === 0 &&
            applicationIds.length === 0 &&
            labels.trim() === '{}') ||
          (!description && !skillId && !expertId && !expertGroupId) ||
          (notificationMode !== 'none' && notificationChannelIds.length === 0)}
        >{busy ? '处理中…' : editingId ? '保存任务' : '创建任务'}</button
      >
      <div class="inline-actions">
        <button
          type="button"
          class="quiet-button"
          disabled={busy || !name}
          on:click={() => createTask('draft')}>暂存草稿</button
        ><button
          type="button"
          class="quiet-button"
          disabled={busy || !name}
          on:click={() => createTask('active', true)}>调试执行</button
        >{#if editingId}<button
            type="button"
            class="quiet-button"
            disabled={busy}
            on:click={resetEditor}>取消编辑</button
          >{/if}
      </div>
    </form>
  </section>
  <section class="panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">TASKS</p>
        <h2>巡检任务</h2>
      </div>
      <span class="count">{tasks.length}</span>
    </div>
    <div class="table-list">
      {#each tasks as task}<article class="list-row">
          <div>
            <strong>{task.name}</strong>
            <p>
              {task.cron} · {task.timezone} · {task.target_resource_ids.length +
                task.target_application_ids.length} 个目标 · {statusLabel(
                task.status
              )}
            </p>
          </div>
          <div class="inline-actions">
            <button
              class="quiet-button"
              disabled={busy}
              on:click={() => editTask(task)}>编辑</button
            ><button
              class="quiet-button"
              disabled={busy || task.status !== 'active'}
              on:click={() => runTask(task)}>立即运行</button
            ><button
              class="quiet-button"
              disabled={busy}
              on:click={() => setStatus(task)}
              >{task.status === 'active' ? '停用' : '启用'}</button
            ><button
              class="secondary"
              disabled={busy}
              on:click={() => {
                deleteError = '';
                deletingTask = task;
              }}>删除</button
            >
          </div>
        </article>{:else}<EmptyState className="empty-state"
          >当前作用域还没有巡检任务。</EmptyState
        >{/each}
    </div>
  </section>
  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">REPORTS</p>
        <h2>运行报告</h2>
      </div>
      <span class="count">{runs.length}</span>
    </div>
    <div class="table-list">
      {#each runs as run}<article class="list-row">
          <div>
            <strong
              >{statusLabel(run.status)}{run.partial
                ? ' · 部分报告'
                : ''}</strong
            >
            <p>
              {new Date(run.window_start).toLocaleString()} · 工具 {run.tool_call_count ??
                0} 次 · 通知 {run.notification_decision ?? '—'}
            </p>
            {#if run.report_markdown}<div
                class="inspection-report diagnosis-markdown"
              >
                {@html renderDiagnosisMarkdown(run.report_markdown)}
              </div>{/if}{#if run.error_message}<p class="danger-text">
                {run.error_message}
              </p>{/if}
          </div>
        </article>{:else}<EmptyState className="empty-state"
          >尚无巡检运行报告。</EmptyState
        >{/each}
    </div>
  </section>
</section>

<style>
  .advanced-fields {
    margin-top: 0.75rem;
  }
  .inspection-report {
    max-height: 16rem;
    overflow: auto;
    white-space: pre-wrap;
    margin: 0.55rem 0 0;
    color: var(--theme-fg-muted);
    font: inherit;
  }
  .danger-text {
    color: var(--theme-danger);
  }
</style>
