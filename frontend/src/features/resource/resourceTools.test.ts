import { describe, expect, it } from 'vitest';
import { resourceToolsFor } from './resourceTools';

describe('resourceToolsFor', () => {
  it('returns a purpose-specific description for every registered tool', () => {
    const kinds = [
      'Docker',
      'Kubernetes',
      'Host',
      'PostgreSQL',
      'MySQL',
      'Oracle',
      'OceanBase',
      'RabbitMQ',
      'NATS',
      'MinIO',
      'Redis',
      'Nacos',
      'Prometheus',
      'Loki',
      'Kafka',
      'RocketMQ',
      'Elasticsearch',
      'Repository'
    ];

    for (const kind of kinds) {
      const tools = resourceToolsFor(kind);
      expect(tools.length, kind).toBeGreaterThan(0);
      expect(
        tools.every(
          ({ name, description }) =>
            Boolean(name.trim()) &&
            Boolean(description.trim()) &&
            description !== '只读诊断工具'
        ),
        kind
      ).toBe(true);
    }
  });

  it('returns no tools for an unsupported resource kind', () => {
    expect(resourceToolsFor('Unsupported')).toEqual([]);
  });

  it('lists the canonical Docker and Nacos health checks', () => {
    expect(
      resourceToolsFor('Docker').some(({ name }) => name === 'docker_health')
    ).toBe(true);
    expect(
      resourceToolsFor('Nacos').some(({ name }) => name === 'nacos_health')
    ).toBe(true);
    expect(
      resourceToolsFor('Prometheus').some(
        ({ name }) => name === 'prometheus_health'
      )
    ).toBe(true);
    expect(
      resourceToolsFor('Loki').some(({ name }) => name === 'loki_health')
    ).toBe(true);
    expect(
      resourceToolsFor('RocketMQ').some(
        ({ name }) => name === 'rocketmq_health'
      )
    ).toBe(true);
    expect(
      resourceToolsFor('Tempo').some(({ name }) => name === 'tempo_health')
    ).toBe(true);
    expect(
      resourceToolsFor('Jaeger').some(({ name }) => name === 'jaeger_health')
    ).toBe(true);
    expect(
      resourceToolsFor('Skywalking').some(
        ({ name }) => name === 'skywalking_health'
      )
    ).toBe(true);
    expect(
      resourceToolsFor('Alertmanager').some(
        ({ name }) => name === 'alertmanager_health'
      )
    ).toBe(true);
  });
});
