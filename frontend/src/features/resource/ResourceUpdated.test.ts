import { afterEach, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Resource } from '../../lib/api';
import ResourceUpdated from './ResourceUpdated.svelte';

let component: ReturnType<typeof mount>;
afterEach(async () => {
  if (component) await unmount(component);
  document.body.innerHTML = '';
});

it.each(['更新人', '系统', undefined])(
  'shows update time and updater %s with a full tooltip',
  (name) => {
    component = mount(ResourceUpdated, {
      target: document.body,
      props: {
        resource: {
          updated_at: 'saved-time',
          updated_by_name: name
        } as Resource,
        formatDate: (value: string) =>
          value === 'saved-time' ? '12月4日 10:30' : 'wrong-time'
      }
    });
    flushSync();
    const value = document.querySelector('strong')!;
    expect(
      document.querySelector('.resource-updated > span')?.textContent
    ).toBe('最近更新');
    expect(value.textContent).toBe(`12月4日 10:30 · ${name || '未记录'}`);
    expect(value.getAttribute('data-tooltip')).toBe(value.textContent);
  }
);
