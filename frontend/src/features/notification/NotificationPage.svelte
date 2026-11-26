<script lang="ts">
  import EmptyState from '../../components/EmptyState.svelte';
  import NotificationChannelFields from './NotificationChannelFields.svelte';
  import { AlertTriangle, Bell, Plus, RefreshCw, Send, ShieldCheck, Trash2 } from 'lucide-svelte';
  import { api, type NotificationChannel, type NotificationProvider } from '../../lib/api';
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

  $: if (scopeId && scopeId !== loadedScopeId) {
    loadedScopeId = scopeId;
    void loadData(scopeId);
  }
  $: activeChannels = channels.filter((channel) => channel.status === 'active').length;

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
      const [nextChannels, nextProviders] = await Promise.all([
        api.notificationChannels(targetScopeId),
        api.notificationProviders(targetScopeId)
      ]);
      if (targetScopeId !== scopeId) return;
      channels = nextChannels;
      providers = nextProviders;
      if (!channelKind)
        channelKind = nextProviders.find((provider) => provider.supported)?.kind ?? '';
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
</script>

<section class="content-grid notification-page">
  <section class="panel wide-panel">
    <div class="panel-heading">
      <div><p class="eyebrow">CHANNELS</p><h2>通知渠道</h2><p>巡检任务直接选择授权渠道；发送条件和报告内容由任务决定。</p></div>
      <button class="secondary compact" type="button" disabled={refreshing} on:click={() => loadData(scopeId, true)} aria-label="刷新通知渠道">
        <RefreshCw size={15} class={refreshing ? 'spin' : ''} />刷新
      </button>
    </div>
    {#if loadError}<div class="notification-error"><AlertTriangle size={15} />{loadError}</div>{/if}
    {#if loading}
      <div class="notification-state"><RefreshCw class="spin" size={22} /><span>正在读取通知渠道。</span></div>
    {:else}
      <div class="notification-summary">
        <span><ShieldCheck size={16} />{activeChannels} 个启用渠道</span>
        <span><Bell size={16} />{channels.length} 个可选渠道</span>
      </div>
      <div class="channel-list">
        {#each channels as channel}
          <article class="channel-row">
            <div class="channel-icon"><Bell size={17} /></div>
            <div class="channel-main"><strong>{channel.name}</strong><span>{channel.kind} · {channel.rate_limit_per_minute} / 分钟 · {channel.inherited ? '继承渠道' : channel.share_with_children ? '向下共享' : '当前范围'}</span></div>
            <span class:disabled={channel.status !== 'active'} class="channel-status">{channel.status === 'active' ? '启用' : '停用'}</span>
            <div class="inline-actions">
              <button class="quiet-button" type="button" disabled={busyAction !== '' || channel.status !== 'active'} on:click={() => testChannel(channel)}><Send size={14} />测试</button>
              {#if !channel.inherited}<button class="quiet-button danger" type="button" disabled={busyAction !== ''} on:click={() => deleteChannel(channel)} aria-label={`删除 ${channel.name}`}><Trash2 size={14} /></button>{/if}
            </div>
          </article>
        {:else}
          <EmptyState className="empty-state">当前范围还没有通知渠道。</EmptyState>
        {/each}
      </div>
    {/if}
  </section>

  <section class="panel wide-panel">
    <div class="panel-heading"><div><p class="eyebrow">NEW CHANNEL</p><h2>新增通知渠道</h2></div></div>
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
      <button class="primary" type="submit" disabled={busyAction !== '' || !channelName || !channelKind}><Plus size={15} />新增渠道</button>
    </form>
  </section>
</section>

<style>
  .notification-error, .notification-summary { display: flex; align-items: center; gap: .45rem; color: var(--theme-fg-muted); }
  .notification-error { color: var(--theme-danger); margin-bottom: .75rem; }
  .notification-summary { margin: .25rem 0 1rem; gap: 1rem; }
  .notification-summary span { display: inline-flex; align-items: center; gap: .35rem; }
  .notification-state { display: flex; min-height: 9rem; align-items: center; justify-content: center; gap: .55rem; color: var(--theme-fg-muted); }
  .channel-list { display: grid; gap: .45rem; }
  .channel-row { display: grid; grid-template-columns: auto minmax(0, 1fr) auto auto; align-items: center; gap: .7rem; padding: .7rem; border-bottom: 1px solid var(--theme-border); }
  .channel-icon { display: grid; place-items: center; width: 2rem; height: 2rem; color: var(--theme-icon-fg); background: var(--theme-icon-bg); border-radius: .4rem; }
  .channel-main { min-width: 0; display: grid; gap: .18rem; }
  .channel-main span { color: var(--theme-fg-muted); font-size: .78rem; }
  .channel-status { color: var(--theme-success); font-size: .8rem; }
  .channel-status.disabled { color: var(--theme-fg-muted); }
  @media (max-width: 720px) { .channel-row { grid-template-columns: auto minmax(0, 1fr); } .channel-status, .inline-actions { grid-column: 2; } }
</style>
