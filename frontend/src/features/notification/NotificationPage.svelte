<script lang="ts">
  import EmptyState from '../../components/EmptyState.svelte';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import NotificationChannelFields from './NotificationChannelFields.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import TextInput from '../../components/TextInput.svelte';
  import {
    AlertTriangle,
    Bell,
    Pencil,
    Plus,
    RefreshCw,
    Send,
    ShieldCheck,
    Trash2,
    X
  } from 'lucide-svelte';
  import {
    api,
    type InspectionNotificationRule,
    type InspectionRuleCondition,
    type NotificationChannel,
    type NotificationProvider
  } from '../../lib/api';
  import { errorMessage as formatErrorMessage } from '../../lib/errorMessage';

  export let scopeId = '';
  export let onNotice: (message: string) => void = () => {};
  export let onError: (message: string) => void = () => {};

  let channels: NotificationChannel[] = [];
  let providers: NotificationProvider[] = [];
  let loadedScopeId = '';
  let loading = false;
  let refreshing = false;
  let busyAction = '';
  let loadError = '';
  let channelName = '';
  let channelKind = '';
  let channelRateLimit = 30;
  let channelShare = false;
  let channelConfig: Record<string, string> = {};
  let rules: InspectionNotificationRule[] = [];
  let editingRuleId = '';
  let ruleName = '';
  let ruleConditions: InspectionRuleCondition[] = [];
  let ruleConditionMatch: 'all' | 'any' = 'all';
  let ruleActiveStart = '';
  let ruleActiveEnd = '';
  let rulePriority = 0;
  let ruleSubjectTemplate =
    'OpsSeek 巡检 · {{ .Task.Name }} · {{ .Result.LevelLabel }}';
  let ruleBodyTemplate =
    '# {{ .Task.Name }}\n\n结果级别：{{ .Result.LevelLabel }}\n\n{{ .Result.Reason }}\n\n{{ .Result.Content }}';
  let ruleChannelIds: string[] = [];

  $: if (scopeId && scopeId !== loadedScopeId) {
    loadedScopeId = scopeId;
    void loadData(scopeId);
  }
  $: activeChannels = channels.filter(
    (channel) => channel.status === 'active'
  ).length;

  function describeError(error: unknown, fallback: string) {
    return formatErrorMessage(error, fallback, {
      forbidden: '当前范围没有通知管理权限。',
      unauthorized: '会话已过期，请重新登录。'
    });
  }

  async function loadData(targetScopeId = scopeId, silent = false) {
    if (!targetScopeId) return;
    if (silent) refreshing = true;
    else loading = true;
    loadError = '';
    try {
      const [nextChannels, nextProviders, nextRules] = await Promise.all([
        api.notificationChannels(targetScopeId),
        api.notificationProviders(targetScopeId),
        api.inspectionNotificationRules(targetScopeId)
      ]);
      if (targetScopeId !== scopeId) return;
      channels = nextChannels;
      providers = nextProviders;
      rules = nextRules;
      if (!channelKind)
        channelKind =
          nextProviders.find((provider) => provider.supported)?.kind ?? '';
    } catch (error) {
      if (targetScopeId === scopeId)
        loadError = describeError(error, '通知渠道加载失败');
    } finally {
      loading = false;
      refreshing = false;
    }
  }

  async function createChannel() {
    busyAction = 'create';
    try {
      const created = await api.createConfiguredNotificationChannel({
        scope_id: scopeId,
        name: channelName.trim(),
        kind: channelKind,
        config: channelConfig,
        status: 'active',
        rate_limit_per_minute: channelRateLimit,
        share_with_children: channelShare
      });
      channels = [created, ...channels];
      channelName = '';
      channelConfig = {};
      onNotice('通知渠道已创建。');
    } catch (error) {
      onError(describeError(error, '创建通知渠道失败'));
    } finally {
      busyAction = '';
    }
  }

  async function testChannel(channel: NotificationChannel) {
    busyAction = `test-${channel.id}`;
    try {
      await api.testConfiguredNotificationChannel(channel.id, scopeId);
      onNotice(`已向「${channel.name}」发送测试通知。`);
    } catch (error) {
      onError(describeError(error, '测试通知渠道失败'));
    } finally {
      busyAction = '';
    }
  }

  async function deleteChannel(channel: NotificationChannel) {
    busyAction = `delete-${channel.id}`;
    try {
      await api.deleteConfiguredNotificationChannel(channel.id, scopeId);
      channels = channels.filter((item) => item.id !== channel.id);
      onNotice(`通知渠道「${channel.name}」已删除。`);
    } catch (error) {
      onError(describeError(error, '删除通知渠道失败'));
    } finally {
      busyAction = '';
    }
  }

  function toggle(values: string[], value: string) {
    return values.includes(value)
      ? values.filter((item) => item !== value)
      : [...values, value];
  }
  function newCondition(): InspectionRuleCondition {
    return {
      field: 'result_level',
      operator: 'equals',
      values: ['warning'],
      value_match: 'any'
    };
  }
  function updateCondition(
    index: number,
    patch: Partial<InspectionRuleCondition>
  ) {
    ruleConditions = ruleConditions.map((condition, current) =>
      current === index ? { ...condition, ...patch } : condition
    );
  }
  function eventValue(event: Event) {
    return (event.currentTarget as HTMLInputElement | HTMLSelectElement).value;
  }
  function setConditionOperator(
    index: number,
    operator: InspectionRuleCondition['operator']
  ) {
    updateCondition(index, {
      operator,
      value_match:
        operator === 'not_equals' || operator === 'not_contains'
          ? 'all'
          : ruleConditions[index].value_match
    });
  }
  function resetRule() {
    editingRuleId = '';
    ruleName = '';
    ruleConditions = [];
    ruleConditionMatch = 'all';
    ruleActiveStart = '';
    ruleActiveEnd = '';
    rulePriority = 0;
    ruleSubjectTemplate =
      'OpsSeek 巡检 · {{ .Task.Name }} · {{ .Result.LevelLabel }}';
    ruleBodyTemplate =
      '# {{ .Task.Name }}\n\n结果级别：{{ .Result.LevelLabel }}\n\n{{ .Result.Reason }}\n\n{{ .Result.Content }}';
    ruleChannelIds = [];
  }
  function editRule(rule: InspectionNotificationRule) {
    editingRuleId = rule.id;
    ruleName = rule.name;
    ruleConditions = rule.conditions.map((condition) => ({
      ...condition,
      values: [...condition.values]
    }));
    ruleConditionMatch = rule.condition_match;
    ruleActiveStart = rule.active_start ?? '';
    ruleActiveEnd = rule.active_end ?? '';
    rulePriority = rule.priority;
    ruleSubjectTemplate = rule.subject_template;
    ruleBodyTemplate = rule.body_template;
    ruleChannelIds = [...rule.channel_ids];
  }
  function conditionText(condition: InspectionRuleCondition) {
    const field =
      condition.field === 'scope_type'
        ? '任务层级'
        : condition.field === 'result_level'
          ? '结果级别'
          : `任务标签 ${condition.label_key || ''}`;
    return `${field} ${condition.operator} ${condition.values.join('、')}`;
  }
  async function saveRule() {
    busyAction = 'rule';
    try {
      const body = {
        scope_id: scopeId,
        name: ruleName.trim(),
        status: 'active',
        conditions: ruleConditions,
        condition_match: ruleConditionMatch,
        active_start: ruleActiveStart,
        active_end: ruleActiveEnd,
        priority: Number(rulePriority),
        subject_template: ruleSubjectTemplate,
        body_template: ruleBodyTemplate,
        channel_ids: ruleChannelIds
      };
      const saved = editingRuleId
        ? await api.updateInspectionNotificationRule(editingRuleId, body)
        : await api.createInspectionNotificationRule(body);
      rules = [saved, ...rules.filter((rule) => rule.id !== saved.id)];
      resetRule();
      onNotice('通知规则已保存。');
    } catch (error) {
      onError(describeError(error, '保存通知规则失败'));
    } finally {
      busyAction = '';
    }
  }
  async function deleteRule(rule: InspectionNotificationRule) {
    busyAction = `rule-${rule.id}`;
    try {
      await api.deleteInspectionNotificationRule(rule.id, scopeId);
      rules = rules.filter((item) => item.id !== rule.id);
      if (editingRuleId === rule.id) resetRule();
      onNotice(`通知规则「${rule.name}」已删除。`);
    } catch (error) {
      onError(describeError(error, '删除通知规则失败'));
    } finally {
      busyAction = '';
    }
  }
</script>

<section class="content-grid notification-page">
  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">CHANNELS</p>
        <h2>通知渠道</h2>
        <p>
          巡检结果由通知规则集中匹配渠道与内容；任务只负责声明结果级别和是否请求通知。
        </p>
      </div>
      <button
        class="secondary compact"
        type="button"
        disabled={refreshing}
        on:click={() => loadData(scopeId, true)}
        aria-label="刷新通知渠道"
      >
        <RefreshCw size={15} class={refreshing ? 'spin' : ''} />刷新
      </button>
    </div>
    {#if loadError}<div class="notification-error">
        <AlertTriangle size={15} />{loadError}
      </div>{/if}
    {#if loading}
      <div class="notification-state">
        <RefreshCw class="spin" size={22} /><span>正在读取通知渠道。</span>
      </div>
    {:else}
      <div class="notification-summary">
        <span><ShieldCheck size={16} />{activeChannels} 个启用渠道</span>
        <span><Bell size={16} />{channels.length} 个可选渠道</span>
      </div>
      <div class="channel-list">
        {#each channels as channel}
          <article class="channel-row">
            <div class="channel-icon"><Bell size={17} /></div>
            <div class="channel-main">
              <strong>{channel.name}</strong><span
                >{channel.kind} · {channel.rate_limit_per_minute} / 分钟 · {channel.inherited
                  ? '继承渠道'
                  : channel.share_with_children
                    ? '向下共享'
                    : '当前范围'}</span
              >
            </div>
            <span
              class:disabled={channel.status !== 'active'}
              class="channel-status"
              >{channel.status === 'active' ? '启用' : '停用'}</span
            >
            <div class="inline-actions">
              <button
                class="quiet-button"
                type="button"
                disabled={busyAction !== '' || channel.status !== 'active'}
                on:click={() => testChannel(channel)}
                ><Send size={14} />测试</button
              >
              {#if !channel.inherited}<button
                  class="quiet-button danger"
                  type="button"
                  disabled={busyAction !== ''}
                  on:click={() => deleteChannel(channel)}
                  aria-label={`删除 ${channel.name}`}
                  ><Trash2 size={14} /></button
                >{/if}
            </div>
          </article>
        {:else}
          <EmptyState className="empty-state"
            >当前范围还没有通知渠道。</EmptyState
          >
        {/each}
      </div>
    {/if}
  </section>

  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">RULES</p>
        <h2>{editingRuleId ? '编辑通知规则' : '新增通知规则'}</h2>
        <p>
          仅在规则生效时段内匹配。多个条件可选择全部满足或任一满足；单个条件内可选择任一值或全部值。
        </p>
      </div>
    </div>
    <form class="stack-form" on:submit|preventDefault={saveRule}>
      <div class="form-grid">
        <FormField label="规则名称" required
          ><TextInput
            bind:value={ruleName}
            required
            maxlength={120}
          /></FormField
        >
        <FormField label="条件关系"
          ><DropdownSelect
            bind:value={ruleConditionMatch}
            options={[
              { value: 'all', label: '全部条件满足' },
              { value: 'any', label: '任一条件满足' }
            ]}
            ariaLabel="条件关系"
          /></FormField
        >
        <FormField label="优先级"
          ><TextInput
            type="number"
            bind:value={rulePriority}
            ariaLabel="规则优先级"
          /></FormField
        >
      </div>
      <fieldset>
        <legend>匹配条件</legend>
        <div class="rule-conditions">
          {#each ruleConditions as condition, index}
            <div class="rule-condition">
              <DropdownSelect
                value={condition.field}
                on:change={(event) =>
                  updateCondition(index, {
                    field: eventValue(
                      event
                    ) as InspectionRuleCondition['field'],
                    label_key:
                      eventValue(event) === 'task_label'
                        ? condition.label_key
                        : ''
                  })}
                options={[
                  { value: 'result_level', label: '结果级别' },
                  { value: 'scope_type', label: '任务层级' },
                  { value: 'task_label', label: '任务标签' }
                ]}
                ariaLabel="条件字段"
              />
              {#if condition.field === 'task_label'}<TextInput
                  value={condition.label_key ?? ''}
                  on:input={(event) =>
                    updateCondition(index, { label_key: eventValue(event) })}
                  placeholder="标签键，例如 env"
                  ariaLabel="标签键"
                />{/if}
              <DropdownSelect
                value={condition.operator}
                on:change={(event) =>
                  setConditionOperator(
                    index,
                    eventValue(event) as InspectionRuleCondition['operator']
                  )}
                options={[
                  { value: 'equals', label: '等于' },
                  { value: 'not_equals', label: '不等于' },
                  { value: 'contains', label: '包含' },
                  { value: 'not_contains', label: '不包含' },
                  { value: 'prefix', label: '前缀' },
                  { value: 'suffix', label: '后缀' }
                ]}
                ariaLabel="条件运算符"
              />
              <TextInput
                value={condition.values.join(', ')}
                on:input={(event) =>
                  updateCondition(index, {
                    values: eventValue(event)
                      .split(',')
                      .map((value: string) => value.trim())
                      .filter(Boolean)
                  })}
                placeholder={condition.field === 'result_level'
                  ? 'warning, critical'
                  : '多个值以逗号分隔'}
                ariaLabel="条件值"
              />
              <DropdownSelect
                value={condition.value_match}
                on:change={(event) =>
                  updateCondition(index, {
                    value_match: eventValue(event) as 'all' | 'any'
                  })}
                options={[
                  { value: 'any', label: '任一值' },
                  { value: 'all', label: '全部值' }
                ]}
                ariaLabel="条件值关系"
              />
              <button
                class="quiet-button danger"
                type="button"
                aria-label="移除条件"
                on:click={() =>
                  (ruleConditions = ruleConditions.filter(
                    (_, current) => current !== index
                  ))}><X size={14} /></button
              >
            </div>
          {:else}<p class="muted">
              不添加条件时，规则会匹配当前范围及其子范围内的所有请求通知结果。
            </p>{/each}
        </div>
        <button
          class="quiet-button"
          type="button"
          on:click={() =>
            (ruleConditions = [...ruleConditions, newCondition()])}
          ><Plus size={14} />添加条件</button
        >
      </fieldset>
      <fieldset>
        <legend>生效时段</legend>
        <div class="form-grid">
          <FormField label="开始时间"
            ><input
              type="time"
              bind:value={ruleActiveStart}
              aria-label="规则开始时间"
            /></FormField
          ><FormField label="结束时间"
            ><input
              type="time"
              bind:value={ruleActiveEnd}
              aria-label="规则结束时间"
            /></FormField
          >
        </div>
        <p class="muted">
          按运行环境时区判断；留空表示全天生效，结束时间早于开始时间时，时段跨越午夜。
        </p>
      </fieldset>
      <fieldset>
        <legend>通知渠道</legend>
        <div class="check-grid">
          {#each channels.filter((channel) => channel.status === 'active') as channel}<label
              class="check-row"
              ><input
                type="checkbox"
                checked={ruleChannelIds.includes(channel.id)}
                on:change={() =>
                  (ruleChannelIds = toggle(ruleChannelIds, channel.id))}
              />{channel.name} · {channel.kind}</label
            >{:else}<p class="muted">请先新增一个可用通知渠道。</p>{/each}
        </div>
      </fieldset>
      <FormField label="标题模板"
        ><TextInput
          bind:value={ruleSubjectTemplate}
          ariaLabel="通知标题模板"
        /></FormField
      >
      <FormField label="正文模板"
        ><TextArea
          rows={6}
          bind:value={ruleBodyTemplate}
          ariaLabel="通知正文模板"
        /></FormField
      >
      <div class="template-help muted">
        <p>
          支持 Go
          模板语法：变量、条件和循环。模板在保存时校验，运行后会渲染为投递快照。
        </p>
        <p>
          根变量：<code>.Task</code>、<code>.Scope</code>、<code>.Run</code
          >、<code>.Result</code>、<code>.Targets</code>、<code>.Alerts</code>。
        </p>
        <p>
          常用字段：<code>&#123;&#123; .Task.Name &#125;&#125;</code>、<code
            >&#123;&#123; .Scope.Type &#125;&#125;</code
          >、<code>&#123;&#123; .Run.WindowStart &#125;&#125;</code>、<code
            >&#123;&#123; .Result.Content &#125;&#125;</code
          >、<code>&#123;&#123; .Result.LevelLabel &#125;&#125;</code>。
        </p>
        <p>
          示例：<code
            >&#123;&#123; if eq .Result.Level "critical"
            &#125;&#125;立即处理&#123;&#123; end &#125;&#125;</code
          >；<code
            >&#123;&#123; range .Alerts &#125;&#125;- [&#123;&#123; .Severity
            &#125;&#125;] &#123;&#123; .Title &#125;&#125;&#123;&#123; end
            &#125;&#125;</code
          >。
        </p>
      </div>
      <div class="inline-actions">
        <button
          class="primary"
          type="submit"
          disabled={busyAction !== '' ||
            !ruleName ||
            ruleChannelIds.length === 0}
          ><Plus size={15} />{editingRuleId ? '保存规则' : '新增规则'}</button
        >{#if editingRuleId}<button
            class="quiet-button"
            type="button"
            disabled={busyAction !== ''}
            on:click={resetRule}>取消编辑</button
          >{/if}
      </div>
    </form>
  </section>

  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">ACTIVE RULES</p>
        <h2>通知规则</h2>
      </div>
    </div>
    <div class="rule-list">
      {#each rules as rule}<article class="rule-row">
          <div class="channel-icon"><Bell size={17} /></div>
          <div class="channel-main">
            <strong>{rule.name}</strong><span
              >{rule.conditions.length
                ? rule.conditions
                    .map(conditionText)
                    .join(rule.condition_match === 'all' ? ' 且 ' : ' 或 ')
                : '匹配所有请求通知结果'} · {rule.active_start
                ? `${rule.active_start}–${rule.active_end}（运行环境时区）`
                : '全天生效'} · {rule.channel_ids.length} 个渠道</span
            >
          </div>
          <div class="inline-actions">
            <button
              class="quiet-button"
              type="button"
              disabled={busyAction !== ''}
              on:click={() => editRule(rule)}
              aria-label={`编辑 ${rule.name}`}><Pencil size={14} /></button
            ><button
              class="quiet-button danger"
              type="button"
              disabled={busyAction !== ''}
              on:click={() => deleteRule(rule)}
              aria-label={`删除 ${rule.name}`}><Trash2 size={14} /></button
            >
          </div>
        </article>{:else}<EmptyState className="empty-state"
          >当前范围还没有通知规则。</EmptyState
        >{/each}
    </div>
  </section>

  <section class="panel wide-panel">
    <div class="panel-heading">
      <div>
        <p class="eyebrow">NEW CHANNEL</p>
        <h2>新增通知渠道</h2>
      </div>
    </div>
    <form class="stack-form" on:submit|preventDefault={createChannel}>
      <div class="form-grid">
        <NotificationChannelFields
          {providers}
          bind:channelName
          bind:channelKind
          bind:channelRateLimit
          bind:channelShare
          bind:channelConfig
        />
      </div>
      <button
        class="primary"
        type="submit"
        disabled={busyAction !== '' || !channelName || !channelKind}
        ><Plus size={15} />新增渠道</button
      >
    </form>
  </section>
</section>

<style>
  .notification-error,
  .notification-summary {
    display: flex;
    align-items: center;
    gap: 0.45rem;
    color: var(--theme-fg-muted);
  }
  .notification-error {
    color: var(--theme-danger);
    margin-bottom: 0.75rem;
  }
  .notification-summary {
    margin: 0.25rem 0 1rem;
    gap: 1rem;
  }
  .notification-summary span {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
  }
  .notification-state {
    display: flex;
    min-height: 9rem;
    align-items: center;
    justify-content: center;
    gap: 0.55rem;
    color: var(--theme-fg-muted);
  }
  .channel-list {
    display: grid;
    gap: 0.45rem;
  }
  .rule-list,
  .rule-conditions {
    display: grid;
    gap: 0.45rem;
  }
  .channel-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto auto;
    align-items: center;
    gap: 0.7rem;
    padding: 0.7rem;
    border-bottom: 1px solid var(--theme-border);
  }
  .rule-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 0.7rem;
    padding: 0.7rem;
    border-bottom: 1px solid var(--theme-border);
  }
  .rule-condition {
    display: grid;
    grid-template-columns: minmax(8rem, 1fr) minmax(8rem, 1fr) minmax(
        7rem,
        0.8fr
      ) minmax(12rem, 1.5fr) minmax(7rem, 0.8fr) auto;
    gap: 0.45rem;
    align-items: center;
  }
  .channel-icon {
    display: grid;
    place-items: center;
    width: 2rem;
    height: 2rem;
    color: var(--theme-icon-fg);
    background: var(--theme-icon-bg);
    border-radius: 0.4rem;
  }
  .channel-main {
    min-width: 0;
    display: grid;
    gap: 0.18rem;
  }
  .channel-main span {
    color: var(--theme-fg-muted);
    font-size: 0.78rem;
  }
  .channel-status {
    color: var(--theme-success);
    font-size: 0.8rem;
  }
  .channel-status.disabled {
    color: var(--theme-fg-muted);
  }
  @media (max-width: 900px) {
    .rule-condition {
      grid-template-columns: 1fr 1fr;
    }
  }
  @media (max-width: 720px) {
    .channel-row,
    .rule-row {
      grid-template-columns: auto minmax(0, 1fr);
    }
    .channel-status,
    .inline-actions {
      grid-column: 2;
    }
  }
</style>
