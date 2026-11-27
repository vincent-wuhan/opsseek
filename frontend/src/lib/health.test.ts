import { describe, expect, it, vi } from 'vitest';
import {
  appURL,
  fetchLiveness,
  toStatusRows,
  type HealthReport
} from './health';

describe('toStatusRows', () => {
  it('maps dependency health to stable status rows', () => {
    const report: HealthReport = {
      status: 'not_ready',
      service: 'opsseek-server',
      version: 'test',
      commit: 'abc123',
      build_time: '2026-01-01T00:00:00Z',
      timestamp: '2026-01-01T00:00:00Z',
      checks: {
        postgres: { status: 'up', latency_ms: 4 },
        redis: { status: 'down', latency_ms: 10 }
      }
    };

    expect(toStatusRows(report)).toEqual([
      { name: 'API', status: 'down' },
      { name: 'PostgreSQL', status: 'up', latency: '4 ms' },
      { name: 'Redis', status: 'down', latency: '10 ms' }
    ]);
  });
});

describe('appURL', () => {
  it('resolves application paths from the document base URI', () => {
    const base = document.createElement('base');
    base.href = 'http://localhost:5173/opsseek/';
    document.head.append(base);

    expect(appURL('/api/v1/teams').toString()).toBe(
      'http://localhost:5173/opsseek/api/v1/teams'
    );

    base.remove();
  });

  it('resolves application paths from a root base URI', () => {
    const base = document.createElement('base');
    base.href = 'http://localhost:5173/';
    document.head.append(base);

    expect(appURL('/api/v1/teams').toString()).toBe(
      'http://localhost:5173/api/v1/teams'
    );

    base.remove();
  });
});

describe('fetchLiveness', () => {
  it('loads backend build metadata from the lightweight liveness endpoint', async () => {
    const base = document.createElement('base');
    base.href = 'http://localhost:5173/opsseek/';
    document.head.append(base);
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(
        new Response(
          JSON.stringify({
            version: 'v1.2.3',
            commit: 'abc123',
            build_time: '2026-11-27T00:00:00Z'
          })
        )
      );

    await expect(fetchLiveness()).resolves.toEqual({
      version: 'v1.2.3',
      commit: 'abc123',
      build_time: '2026-11-27T00:00:00Z'
    });
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      'http://localhost:5173/opsseek/health/live'
    );
    base.remove();
  });
});
