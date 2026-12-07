<script lang="ts">
  import type { ApplicationInstance } from '../../lib/api';
  export let instances: Array<
    Pick<ApplicationInstance, 'id' | 'name' | 'endpoints' | 'endpoints_pending'>
  > = [];
  export let showInstanceNames = true;
</script>

<span class="application-endpoints">
  {#each instances as instance (instance.id)}
    <span
      class="instance-endpoints"
      data-tooltip={instance.name +
        '：' +
        (instance.endpoints?.join('、') ||
          (instance.endpoints_pending ? '正在获取端点' : '未发现端点'))}
    >
      {#if showInstanceNames}<small>{instance.name}</small>{/if}
      <span
        >{instance.endpoints?.join('、') ||
          (instance.endpoints_pending ? '获取中…' : '—')}</span
      >
    </span>
  {:else}<span>—</span>{/each}
</span>

<style>
  .application-endpoints {
    display: grid;
    gap: 4px;
    min-width: 0;
    width: 100%;
  }
  .instance-endpoints {
    display: flex;
    align-items: baseline;
    gap: 6px;
    min-width: 0;
  }
  .instance-endpoints small {
    flex: 0 1 auto;
    max-width: 35%;
    color: var(--theme-fg-muted);
    font-size: 10px;
  }
  .instance-endpoints > span {
    flex: 1;
    min-width: 0;
    color: var(--theme-fg);
  }
  .instance-endpoints > * {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
</style>
