<script lang="ts">
  import type { Resource } from '../../lib/api';

  export let resource: Resource;
  export let formatDate: (value: string) => string;
  $: summary = `${formatDate(resource.updated_at)} · ${resource.updated_by_name || '未记录'}`;
</script>

<div class="resource-updated">
  <span>最近更新</span><strong data-tooltip={summary}>{summary}</strong>
</div>
