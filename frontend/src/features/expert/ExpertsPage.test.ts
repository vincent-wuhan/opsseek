import { afterEach, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import ExpertsPage from './ExpertsPage.svelte';
import { api } from '../../lib/api';

let component: ReturnType<typeof mount>;
afterEach(async () => {
  if (component) await unmount(component);
  document.body.innerHTML = '';
  vi.restoreAllMocks();
});

it('shows all experts and groups when no kind filters are selected', async () => {
  vi.spyOn(api, 'expertGroups').mockResolvedValue({
    items: [
      {
        id: 'group-id',
        scope_id: 'scope',
        source: 'user',
        name: '测试专家组',
        description: '',
        tags: [],
        config: { version: '1.0.0' },
        status: 'active'
      }
    ]
  });
  component = mount(ExpertsPage, {
    target: document.body,
    props: {
      profiles: [
        {
          id: 'expert-id',
          scope_id: 'scope',
          source: 'user',
          name: '测试专家',
          description: '',
          tags: [],
          config: { version: '1.0.0' },
          status: 'active'
        }
      ],
      scopeId: 'scope',
      scopeName: () => '平台',
      onNotice: () => {},
      onError: () => {}
    }
  });
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain('测试专家组')
  );

  const filters = document.querySelectorAll<HTMLButtonElement>(
    '.expert-kind-filters button'
  );
  filters[0].click();
  filters[1].click();
  flushSync();

  expect(filters[0].getAttribute('aria-pressed')).toBe('false');
  expect(filters[1].getAttribute('aria-pressed')).toBe('false');
  expect(document.body.textContent).toContain('测试专家');
  expect(document.body.textContent).toContain('测试专家组');
});
