import { cp, mkdir } from 'node:fs/promises';
import { dirname, resolve } from 'node:path';

const assets = [
  'js/lute/lute.min.js',
  'js/i18n/zh_CN.js',
  'js/icons/ant.js',
  'js/highlight.js/highlight.min.js',
  'js/highlight.js/third-languages.js',
  'js/highlight.js/styles/github.min.css',
  'js/highlight.js/styles/github-dark.min.css'
];

for (const asset of assets) {
  const target = resolve('public/vditor/dist', asset);
  await mkdir(dirname(target), { recursive: true });
  await cp(resolve('node_modules/vditor/dist', asset), target);
}
