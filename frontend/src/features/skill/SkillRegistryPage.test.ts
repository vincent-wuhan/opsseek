import { afterEach, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import SkillRegistryPage from './SkillRegistryPage.svelte';
import { api, type SkillCatalogItem } from '../../lib/api';

let component: ReturnType<typeof mount>;
afterEach(async () => {
  if (component) await unmount(component);
  document.body.innerHTML = '';
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it.each([
  { canManage: true, count: 3 },
  { canManage: false, count: 3 },
  { canManage: true, count: 0 },
  { canManage: false, count: 0 }
])(
  'shows $count references with management permission $canManage',
  async ({ canManage, count }) => {
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe() {}
        unobserve() {}
        disconnect() {}
      }
    );
    Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
      configurable: true,
      value: vi.fn()
    });
    Object.defineProperty(HTMLDialogElement.prototype, 'close', {
      configurable: true,
      value: vi.fn()
    });
    const references = vi
      .spyOn(api, 'capabilityReferences')
      .mockResolvedValue([
        { kind: 'inspection_task', id: 'task', name: '每日巡检' }
      ]);
    component = mount(SkillRegistryPage, {
      target: document.body,
      props: {
        skills: [
          {
            id: 'skill',
            scope_id: 'scope',
            name: '数据库技能',
            identifier: 'database',
            description: '检查',
            source: 'user',
            status: 'active',
            default_version_id: '',
            maintainer: '',
            tags: [],
            reference_count: count
          } as SkillCatalogItem
        ],
        scopeId: 'scope',
        scopeName: () => '平台',
        manageScopes: canManage
          ? [{ id: 'scope', name: '平台', type: 'platform' }]
          : [],
        onNotice: () => {},
        onError: () => {}
      }
    });
    flushSync();
    expect(document.body.textContent).toContain('引用次数');
    expect(
      document.querySelector('tbody tr td:nth-child(4)')?.textContent?.trim()
    ).toBe(String(count));
    const button = document.querySelector<HTMLButtonElement>(
      '[aria-label="查看 数据库技能 的引用"]'
    );
    if (!canManage) {
      expect(button).toBeNull();
      expect(references).not.toHaveBeenCalled();
      return;
    }
    expect(button?.textContent).toBe(String(count));
    button!.click();
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('每日巡检')
    );
    expect(references).toHaveBeenCalledWith('skills', 'skill');
  }
);

it('loads object-grouped tool documentation while editing a skill', async () => {
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
  );
  Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
    configurable: true,
    value: vi.fn()
  });
  Object.defineProperty(HTMLDialogElement.prototype, 'close', {
    configurable: true,
    value: vi.fn()
  });
  const version = {
    id: 'version',
    skill_id: 'skill',
    version: 1,
    document: {
      frontmatter: {
        name: '数据库技能',
        description: '检查数据库',
        fields: {}
      },
      body: '检查说明',
      content_sha256: 'hash'
    },
    content_sha256: 'hash',
    origin: 'user',
    issues: [],
    files: [{ path: 'SKILL.md', size: 12, sha256: 'hash' }],
    status: 'draft',
    created_at: '2026-11-25T00:00:00Z'
  };
  vi.spyOn(api, 'skillVersions').mockResolvedValue([version]);
  vi.spyOn(api, 'skillVersion').mockResolvedValue(version);
  vi.spyOn(api, 'capabilityReferences').mockResolvedValue([]);
  vi.spyOn(api, 'skillFile').mockResolvedValue({
    arrayBuffer: async () =>
      new TextEncoder().encode(
        '---\nname: "数据库技能"\ndescription: "检查数据库"\nmetadata:\n  applicable-objects: "PostgreSQL, MCP·mcp-1"\n---\n\n检查说明'
      ).buffer
  } as Blob);
  const catalog = vi.spyOn(api, 'skillToolCatalog').mockResolvedValue({
    items: [
      {
        object: 'PostgreSQL',
        tools: [
          {
            name: 'postgresql_query',
            short_description: '执行只读查询',
            description:
              '简短描述：执行只读查询\n\n出参说明：返回查询行\n\n使用方法：提供只读 SQL。',
            input_schema: {
              required: ['query'],
              properties: {
                query: {
                  type: 'string',
                  description: '只读 SQL 查询语句',
                  maxLength: 1000
                }
              }
            },
            read_only: true
          }
        ]
      }
    ]
  });
  const discovered = vi.spyOn(api, 'discoverMCP').mockResolvedValue({
    id: 'snapshot',
    server_resource_id: 'mcp-1',
    scope_id: 'scope',
    protocol_version: '2025-03-26',
    server_name: '订单 MCP',
    server_version: '1',
    content_hash: 'hash',
    tools: [
      {
        name: 'orders_lookup',
        description: '查询订单状态。',
        input_schema: { properties: { order_id: { type: 'string' } } }
      }
    ],
    status: 'succeeded',
    created_at: '2026-11-25T00:00:00Z',
    untrusted: true
  });
  component = mount(SkillRegistryPage, {
    target: document.body,
    props: {
      skills: [
        {
          id: 'skill',
          scope_id: 'scope',
          name: '数据库技能',
          identifier: 'database',
          description: '检查',
          source: 'user',
          status: 'active',
          default_version_id: 'version',
          maintainer: '',
          tags: []
        } as SkillCatalogItem
      ],
      resources: [
        {
          id: 'mcp-1',
          scope_id: 'scope',
          kind: 'MCP',
          schema_version: 1,
          name: '订单 MCP',
          labels: {},
          config: {},
          created_at: '2026-11-25T00:00:00Z',
          updated_at: '2026-11-25T00:00:00Z'
        }
      ],
      scopeId: 'scope',
      scopeName: () => '平台',
      manageScopes: [{ id: 'scope', name: '平台', type: 'platform' }],
      onNotice: () => {},
      onError: () => {}
    }
  });
  flushSync();
  document
    .querySelector<HTMLButtonElement>('[aria-label="查看 数据库技能"]')!
    .click();
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain('编辑版本')
  );
  [...document.querySelectorAll<HTMLButtonElement>('button')]
    .find((button) => button.textContent?.trim() === '编辑版本')
    ?.click();
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain('工具目录')
  );
  expect(catalog).toHaveBeenCalled();
  await vi.waitFor(() => expect(discovered).toHaveBeenCalledWith('mcp-1'));
  expect(document.body.textContent).toContain('执行只读查询');
  expect(document.body.textContent).toContain('动态工具 · 订单 MCP');
  expect(document.body.textContent).toContain('查询订单状态');
  const tool = document.querySelector<HTMLDetailsElement>('.skill-tool-item');
  expect(tool?.open).toBe(false);
  tool?.querySelector('summary')?.click();
  flushSync();
  expect(document.body.textContent).toContain('出参说明');
  expect(document.body.textContent).toContain('只读 SQL 查询语句');
  expect(document.body.textContent).toContain('必填');
  expect(document.body.textContent).toContain('最长：1000');
  expect(document.body.textContent).toContain('完整输入 Schema');
});
