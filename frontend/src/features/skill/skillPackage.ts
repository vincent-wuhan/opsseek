export type SkillPackageEntry = {
  path: string;
  content: BlobPart;
};

function uint16(value: number) {
  const bytes = new Uint8Array(2);
  new DataView(bytes.buffer).setUint16(0, value, true);
  return bytes;
}

function uint32(value: number) {
  const bytes = new Uint8Array(4);
  new DataView(bytes.buffer).setUint32(0, value >>> 0, true);
  return bytes;
}

function crc32(bytes: Uint8Array) {
  let crc = 0xffffffff;
  for (const byte of bytes) {
    crc ^= byte;
    for (let bit = 0; bit < 8; bit += 1)
      crc = crc & 1 ? (crc >>> 1) ^ 0xedb88320 : crc >>> 1;
  }
  return (crc ^ 0xffffffff) >>> 0;
}

function buffer(bytes: Uint8Array): ArrayBuffer {
  return bytes.buffer.slice(
    bytes.byteOffset,
    bytes.byteOffset + bytes.byteLength
  ) as ArrayBuffer;
}

async function contentBytes(content: BlobPart) {
  if (typeof content === 'string') return new TextEncoder().encode(content);
  if (content instanceof ArrayBuffer) return new Uint8Array(content);
  if (ArrayBuffer.isView(content))
    return new Uint8Array(
      content.buffer.slice(
        content.byteOffset,
        content.byteOffset + content.byteLength
      )
    );
  return new Uint8Array(await content.arrayBuffer());
}

// The server accepts ordinary ZIP archives. Storing entries avoids another dependency.
export async function createSkillPackage(entries: SkillPackageEntry[]) {
  const encoder = new TextEncoder();
  const local: ArrayBuffer[] = [];
  const central: ArrayBuffer[] = [];
  let offset = 0;
  let centralSize = 0;

  for (const entry of entries) {
    const name = encoder.encode(entry.path);
    const data = await contentBytes(entry.content);
    const checksum = crc32(data);
    const header = [
      uint32(0x04034b50),
      uint16(20),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(checksum),
      uint32(data.length),
      uint32(data.length),
      uint16(name.length),
      uint16(0),
      name,
      data
    ];
    local.push(...header.map((part) => buffer(part)));
    const record = [
      uint32(0x02014b50),
      uint16(20),
      uint16(20),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(checksum),
      uint32(data.length),
      uint32(data.length),
      uint16(name.length),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(0),
      uint32(offset),
      name
    ].map((part) => buffer(part));
    central.push(...record);
    centralSize += record.reduce((total, part) => total + part.byteLength, 0);
    offset += 30 + name.length + data.length;
  }

  const end = [
    uint32(0x06054b50),
    uint16(0),
    uint16(0),
    uint16(entries.length),
    uint16(entries.length),
    uint32(centralSize),
    uint32(offset),
    uint16(0)
  ];
  const parts = [...local, ...central, ...end.map(buffer)];
  const archive = new Uint8Array(
    parts.reduce((total, part) => total + part.byteLength, 0)
  );
  let position = 0;
  for (const part of parts) {
    archive.set(new Uint8Array(part), position);
    position += part.byteLength;
  }
  return archive.buffer;
}
