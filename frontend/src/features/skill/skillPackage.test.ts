import { describe, expect, it } from 'vitest';
import { createSkillPackage } from './skillPackage';

function uint16(bytes: Uint8Array, offset: number) {
  return bytes[offset] | (bytes[offset + 1] << 8);
}

function uint32(bytes: Uint8Array, offset: number) {
  return (
    (bytes[offset] |
      (bytes[offset + 1] << 8) |
      (bytes[offset + 2] << 16) |
      (bytes[offset + 3] << 24)) >>>
    0
  );
}

describe('createSkillPackage', () => {
  it('writes SKILL.md and standard package files as a ZIP', async () => {
    const archive = await createSkillPackage([
      { path: 'SKILL.md', content: 'skill' },
      { path: 'references/runbook.md', content: 'reference' },
      { path: 'assets/logo.bin', content: new Uint8Array([1, 2, 3]) },
      { path: 'examples/incident.md', content: 'example' },
      { path: 'scripts/check.sh', content: '#!/bin/sh' }
    ]);
    const bytes = new Uint8Array(archive);
    const decoder = new TextDecoder();
    let offset = 0;
    const files: Record<string, string> = {};

    for (let index = 0; index < 5; index += 1) {
      expect(uint32(bytes, offset)).toBe(0x04034b50);
      const nameLength = uint16(bytes, offset + 26);
      const dataLength = uint32(bytes, offset + 18);
      const name = decoder.decode(
        bytes.slice(offset + 30, offset + 30 + nameLength)
      );
      const dataStart = offset + 30 + nameLength;
      files[name] = decoder.decode(
        bytes.slice(dataStart, dataStart + dataLength)
      );
      offset = dataStart + dataLength;
    }

    expect(files).toMatchObject({
      'SKILL.md': 'skill',
      'references/runbook.md': 'reference',
      'examples/incident.md': 'example',
      'scripts/check.sh': '#!/bin/sh'
    });
    expect(files['assets/logo.bin']).toHaveLength(3);
    expect(uint32(bytes, offset)).toBe(0x02014b50);
    expect(uint32(bytes, bytes.length - 22)).toBe(0x06054b50);
  });
});
