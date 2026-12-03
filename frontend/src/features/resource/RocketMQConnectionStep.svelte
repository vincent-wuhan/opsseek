<script lang="ts">
  import type { Resource } from '../../lib/api';
  import DropdownSelect from '../../components/DropdownSelect.svelte';
  import FormField from '../../components/FormField.svelte';
  import PasswordInput from '../../components/PasswordInput.svelte';
  import TextArea from '../../components/TextArea.svelte';
  import TextInput from '../../components/TextInput.svelte';

  export let accessMode: 'direct' | 'agent' = 'direct';
  export let nameServers = '';
  export let brokerAddress = '';
  export let namespace = '';
  export let accessKey = '';
  export let secretKey = '';
  export let timeoutSeconds = 10;
  export let mcpServerResourceId = '';
  export let mcpServers: Resource[] = [];
  export let configurationAttempted = false;
  export let onConfigurationChange: () => void = () => {};

  $: mcpServerOptions = mcpServers.map((server) => ({ value: server.id, label: server.name }));
  let showTargetConfiguration = false;
</script>

{#if accessMode === 'agent'}
  <div class="docker-agent-connection-row">
    <FormField label="关联 MCP" required asLabel={false} invalid={configurationAttempted && !mcpServerResourceId}><DropdownSelect bind:value={mcpServerResourceId} options={mcpServerOptions} placeholder="请选择活动的 MCP" ariaLabel="关联 MCP" invalid={configurationAttempted && !mcpServerResourceId} on:change={onConfigurationChange} /></FormField>
    <button class="agent-advanced-link" type="button" on:click={() => (showTargetConfiguration = !showTargetConfiguration)}>{showTargetConfiguration ? '收起高级选项' : '高级选项'}</button>
  </div>
{/if}

{#if accessMode !== 'agent' || showTargetConfiguration}
  <div class="docker-form-grid">
    <FormField label="NameServer 地址" required invalid={configurationAttempted && !nameServers.trim()}><TextArea bind:value={nameServers} rows={3} placeholder="每行一个地址，例如 namesrv-1:9876" on:input={onConfigurationChange} /></FormField>
    <FormField label="Broker 地址"><TextInput bind:value={brokerAddress} placeholder="可选；用于订阅组查询，例如 broker-a:10911" on:input={onConfigurationChange} /></FormField>
    <FormField label="Namespace"><TextInput bind:value={namespace} placeholder="可选" on:input={onConfigurationChange} /></FormField>
    <FormField label="AccessKey"><TextInput bind:value={accessKey} on:input={onConfigurationChange} /></FormField>
    <FormField label="SecretKey"><PasswordInput bind:value={secretKey} ariaLabel="SecretKey" on:input={onConfigurationChange} /></FormField>
    <FormField label="超时时间（秒）"><TextInput type="number" min="1" max="300" bind:value={timeoutSeconds} on:input={onConfigurationChange} /></FormField>
  </div>
{/if}
