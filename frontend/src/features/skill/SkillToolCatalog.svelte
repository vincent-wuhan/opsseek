<script lang="ts">
  import { onMount } from 'svelte';
  import {
    api,
    type SkillToolCatalogGroup,
    type SkillToolCatalogItem,
    type SkillToolParameter
  } from '../../lib/api';
  import { errorMessage } from '../../lib/errorMessage';

  let groups: SkillToolCatalogGroup[] = [];
  export let applicableObjects: string[] = [];
  export let mcpResources: { id: string; name: string }[] = [];
  let dynamicGroups: SkillToolCatalogGroup[] = [];
  let dynamicErrors: string[] = [];
  let dynamicLoading = false;
  let mcpKey = '';
  let loading = true;
  let error = '';
  let query = '';
  $: visibleGroups = [
    ...groups
      .filter((group) => groupMatchesApplicableObjects(group.object))
      .map((group) => ({ ...group, object: `内置工具 · ${group.object}` })),
    ...dynamicGroups
  ];
  $: filteredGroups = visibleGroups
    .map((group) => ({
      ...group,
      tools: group.tools.filter((tool) =>
        `${tool.name} ${tool.short_description} ${tool.description}`
          .toLowerCase()
          .includes(query.trim().toLowerCase())
      )
    }))
    .filter((group) => group.tools.length > 0);

  onMount(async () => {
    try {
      groups = (await api.skillToolCatalog()).items;
    } catch (e) {
      error = errorMessage(e, '工具目录加载失败');
    } finally {
      loading = false;
    }
  });

  $: {
    const nextKey = mcpResources
      .map((resource) => `${resource.id}:${resource.name}`)
      .sort()
      .join('|');
    if (nextKey !== mcpKey) {
      mcpKey = nextKey;
      void loadDynamicTools(mcpResources);
    }
  }

  function groupMatchesApplicableObjects(object: string) {
    const selected = applicableObjects
      .filter((item) => !item.startsWith('MCP·'))
      .map((item) => item.toLowerCase());
    if (!selected.length) return true;
    if (object === '项目与应用') return selected.includes('application');
    return selected.includes(object.toLowerCase());
  }

  function shortDescription(description: string, fallback: string) {
    const value = description.trim();
    if (!value) return fallback;
    return value.split(/[\n。！？!?]/, 1)[0].slice(0, 160);
  }

  async function loadDynamicTools(resources: { id: string; name: string }[]) {
    if (!resources.length) {
      dynamicGroups = [];
      dynamicErrors = [];
      dynamicLoading = false;
      return;
    }
    dynamicLoading = true;
    const results = await Promise.all(
      resources.map(async (resource) => {
        try {
          const snapshot = await api.discoverMCP(resource.id);
          return {
            group: {
              object: `动态工具 · ${resource.name}`,
              tools: snapshot.tools.map((tool) => ({
                name: tool.name,
                short_description: shortDescription(tool.description, tool.name),
                description: tool.description || '远端 MCP 服务未提供工具说明。',
                input_schema: tool.input_schema as SkillToolCatalogItem['input_schema'],
                read_only: false
              }))
            } satisfies SkillToolCatalogGroup,
            error: ''
          };
        } catch (e) {
          return { group: null, error: `${resource.name}：${errorMessage(e, '工具发现失败')}` };
        }
      })
    );
    if (resources.map((resource) => `${resource.id}:${resource.name}`).sort().join('|') !== mcpKey)
      return;
    dynamicGroups = results.flatMap((result) => (result.group ? [result.group] : []));
    dynamicErrors = results.flatMap((result) => (result.error ? [result.error] : []));
    dynamicLoading = false;
  }

  function descriptionSections(tool: SkillToolCatalogItem) {
    return tool.description
      .split(/\n\n/)
      .map((section) => {
        const separator = section.indexOf('：');
        return separator < 0
          ? { title: '说明', text: section }
          : {
              title: section.slice(0, separator),
              text: section.slice(separator + 1).trim()
            };
      })
      .filter((section) => section.title !== '简短描述' && section.text);
  }

  function constraints(parameter: SkillToolParameter) {
    return [
      parameter.format ? `格式：${parameter.format}` : '',
      parameter.minimum !== undefined ? `最小值：${parameter.minimum}` : '',
      parameter.maximum !== undefined ? `最大值：${parameter.maximum}` : '',
      parameter.minLength !== undefined ? `最短：${parameter.minLength}` : '',
      parameter.maxLength !== undefined ? `最长：${parameter.maxLength}` : '',
      parameter.minItems !== undefined ? `最少项：${parameter.minItems}` : '',
      parameter.maxItems !== undefined ? `最多项：${parameter.maxItems}` : '',
      parameter.enum?.length ? `可选值：${parameter.enum.join('、')}` : ''
    ]
      .filter(Boolean)
      .join(' · ');
  }
</script>

<aside class="skill-tool-catalog" aria-label="内置工具目录">
  <header>
    <h3>工具目录</h3>
    <p>按对象查阅工具用途、输入参数和调用注意事项。</p>
  </header>
  <input
    class="skill-tool-search"
    type="search"
    bind:value={query}
    aria-label="筛选工具目录"
    placeholder="按工具名或说明筛选"
  />
  {#if loading}<p class="skill-hint">正在加载工具目录…</p>
  {:else if error}<p class="skill-tool-error theme-status-danger">{error}</p>
  {:else if dynamicLoading}<p class="skill-hint">正在发现所选 MCP 的工具…</p>
  {:else if !visibleGroups.length && !dynamicErrors.length}<p class="skill-hint">暂无匹配的工具信息。</p>
  {:else if !filteredGroups.length}<p class="skill-hint">没有匹配的工具。</p>
  {:else}<div class="skill-tool-groups">
      {#each dynamicErrors as item}<p class="skill-tool-error theme-status-danger"
          >动态工具发现失败：{item}</p
        >{/each}
      {#each filteredGroups as group (group.object)}
        <section class="skill-tool-group">
          <h4>{group.object}</h4>
          {#if group.object.startsWith('动态工具')}<p class="skill-hint"
              >远端工具目录仅供编写参考；实际可用工具、Schema、权限和只读属性以执行时发现与策略校验为准。</p
            >{/if}
          {#each group.tools as tool (tool.name)}
            <details class="skill-tool-item">
              <summary>
                <code>{tool.name}</code>
                <span>{tool.short_description}</span>
              </summary>
              <div class="skill-tool-details">
                {#each descriptionSections(tool) as section}
                  <section>
                    <h5>{section.title}</h5>
                    <p>{section.text}</p>
                  </section>
                {/each}
                <section>
                  <h5>输入参数</h5>
                  {#if Object.keys(tool.input_schema.properties ?? {}).length}
                    <ul class="skill-tool-parameters">
                      {#each Object.entries(tool.input_schema.properties ?? {}) as [name, parameter] (name)}
                        <li>
                          <div>
                            <code>{name}</code>
                            <span
                              >{parameter.type ??
                                '未注明类型'}{tool.input_schema.required?.includes(
                                name
                              )
                                ? ' · 必填'
                                : ' · 可选'}</span
                            >
                          </div>
                          {#if parameter.description}<p>
                              {parameter.description}
                            </p>{/if}
                          {#if constraints(parameter)}<small
                              >{constraints(parameter)}</small
                            >{/if}
                        </li>
                      {/each}
                    </ul>
                  {:else}<p>无需额外输入参数。</p>{/if}
                  {#if tool.input_schema.anyOf?.length}<p
                      class="skill-tool-schema-note"
                    >
                      输入条件：满足以下任一组必填参数：{tool.input_schema.anyOf
                        .map((option) => option.required?.join('、') ?? '')
                        .filter(Boolean)
                        .join('；')}
                    </p>{/if}
                </section>
                <details class="skill-tool-raw-schema">
                  <summary>完整输入 Schema</summary>
                  <pre>{JSON.stringify(tool.input_schema, null, 2)}</pre>
                </details>
                <p class="skill-tool-readonly">
                  {tool.read_only ? '只读工具' : '可能产生变更的工具'}
                </p>
              </div>
            </details>
          {/each}
        </section>
      {/each}
    </div>{/if}
</aside>
