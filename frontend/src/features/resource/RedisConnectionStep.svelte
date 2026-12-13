<script lang="ts">
  import type { Resource } from '../../lib/api';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import PasswordInput from '../../components/PasswordInput.svelte';
  import TextInput from '../../components/TextInput.svelte';
  export let accessMode: 'direct' | 'agent' = 'direct';
  export let host = '';
  export let port = 6379;
  export let database = 0;
  export let username = '';
  export let password = '';
  export let timeoutSeconds = 10;
  export let mcpServerResourceId = '';
  export let mcpServers: Resource[] = [];
  export let configurationAttempted = false;
  export let resourceLabel = 'Redis';
  export let onConfigurationChange: () => void = () => {};
  $: mcpServerOptions = mcpServers.map((server) => ({
    value: server.id,
    label: server.name
  }));
  let showTargetConfiguration = false;
</script>

{#if accessMode === 'agent'}
  <div class="docker-agent-connection-row">
    <FormField
      label="关联 MCP"
      required
      asLabel={false}
      invalid={configurationAttempted && !mcpServerResourceId}
      ><DropdownSelect
        bind:value={mcpServerResourceId}
        options={mcpServerOptions}
        placeholder="请选择活动的 MCP"
        ariaLabel="关联 MCP"
        invalid={configurationAttempted && !mcpServerResourceId}
        on:change={onConfigurationChange}
      /></FormField
    >
    <button
      class="agent-advanced-link"
      type="button"
      on:click={() => (showTargetConfiguration = !showTargetConfiguration)}
      >{showTargetConfiguration ? '收起高级选项' : '高级选项'}</button
    >
  </div>
  <p class="docker-field-help">
    {resourceLabel} Agent 通过关联 MCP 提供统一只读工具。
  </p>
{/if}
{#if accessMode !== 'agent' || showTargetConfiguration}
  <div class="docker-form-grid">
    <FormField
      label={`${resourceLabel} 主机`}
      required
      invalid={configurationAttempted && !host.trim()}
      ><TextInput
        bind:value={host}
        required
        invalid={configurationAttempted && !host.trim()}
        on:input={onConfigurationChange}
        placeholder="例如 cache.example.com"
      /></FormField
    ><FormField label="端口" required
      ><TextInput
        type="number"
        min="1"
        max="65535"
        bind:value={port}
        on:input={onConfigurationChange}
      /></FormField
    ><FormField label="数据库编号"
      ><TextInput
        type="number"
        min="0"
        bind:value={database}
        on:input={onConfigurationChange}
      /></FormField
    ><FormField label="用户名（可选）"
      ><TextInput
        bind:value={username}
        on:input={onConfigurationChange}
      /></FormField
    ><FormField label="密码（可选）"
      ><PasswordInput
        bind:value={password}
        on:input={onConfigurationChange}
        ariaLabel="密码"
      /></FormField
    ><FormField label="超时时间（秒）"
      ><TextInput
        type="number"
        min="1"
        max="300"
        bind:value={timeoutSeconds}
        on:input={onConfigurationChange}
      /></FormField
    >
  </div>
{/if}
