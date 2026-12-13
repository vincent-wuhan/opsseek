import { svelte } from '@sveltejs/vite-plugin-svelte';
import type { OutputChunk } from 'rollup';
import { defineConfig, type Plugin } from 'vite';

const basePathPattern =
  /^\/(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)(?:\/[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)*$/;
const mermaidPackagePattern =
  /\/node_modules\/(?:mermaid|@mermaid-js|@braintree|@upsetjs|chevrotain|cytoscape(?:-[^/]+)?|d3(?:-[^/]+)?|dagre-d3-es|dayjs|dompurify|elkjs|es-toolkit|katex|khroma|roughjs|stylis|ts-dedent)\//;
const maxRegularChunkBytes = 800 * 1024;
const maxElkChunkBytes = 1600 * 1024;
const isElkChunk = (fileName: string) =>
  fileName.split('/').at(-1)?.startsWith('elk-') ?? false;

function enforceBundleBudget(): Plugin {
  return {
    name: 'opsseek-bundle-budget',
    generateBundle(_options, bundle) {
      const chunks = Object.values(bundle).filter(
        (item): item is OutputChunk => item.type === 'chunk'
      );
      const oversized = chunks.filter(
        (chunk) =>
          !isElkChunk(chunk.fileName) &&
          chunk.code.length > maxRegularChunkBytes
      );
      if (oversized.length) {
        this.error(
          `JavaScript chunk exceeds 800 kB: ${oversized.map((chunk) => chunk.fileName).join(', ')}`
        );
      }

      const elkChunks = chunks.filter((chunk) => isElkChunk(chunk.fileName));
      if (elkChunks.some((chunk) => chunk.code.length > maxElkChunkBytes)) {
        this.error('Mermaid ELK lazy chunk exceeds 1.6 MB');
      }

      const chunksByFileName = new Map<string, OutputChunk>(
        chunks.map((chunk) => [chunk.fileName, chunk])
      );
      const reachesElk = (
        chunk: OutputChunk | undefined,
        seen = new Set<string>()
      ): boolean => {
        if (!chunk || !seen.add(chunk.fileName)) return false;
        return chunk.imports.some(
          (fileName: string) =>
            isElkChunk(fileName) ||
            reachesElk(chunksByFileName.get(fileName), seen)
        );
      };
      for (const entry of chunks.filter((chunk) => chunk.isEntry)) {
        if (reachesElk(entry))
          this.error(
            `Entry chunk statically imports Mermaid ELK: ${entry.fileName}`
          );
      }
    }
  };
}

export default defineConfig(({ command, mode }) => {
  const basePath = process.env.OPSK_BASE_PATH ?? '/opsseek';
  if (
    basePath !== '/' &&
    (basePath.length > 128 || !basePathPattern.test(basePath))
  ) {
    throw new Error(
      'OPSK_BASE_PATH must be / or a slash-prefixed path of lowercase letters, digits, or internal hyphens'
    );
  }

  const baseHref = basePath === '/' ? '/' : `${basePath}/`;
  const route = (suffix: string) =>
    basePath === '/' ? suffix : `${basePath}${suffix}`;
  // The development proxy terminates the browser origin at Vite and forwards
  // to the API port. Mark the forwarded request as local same-origin so the
  // API's CSRF/CORS checks do not reject the default development setup.
  const apiProxy = {
    target: 'http://localhost:8080',
    changeOrigin: true,
    headers: { Origin: 'http://localhost:8080' }
  };
  return {
    resolve: mode === 'test' ? { conditions: ['browser'] } : undefined,
    base: command === 'serve' ? baseHref : './',
    plugins: [
      svelte(),
      {
        name: 'opsseek-development-base',
        transformIndexHtml(html) {
          if (command !== 'serve') {
            return html;
          }
          return html.replace(
            'href="./" data-opsk-runtime-base',
            `href="${baseHref}" data-opsk-runtime-base`
          );
        }
      },
      enforceBundleBudget()
    ],
    server: {
      port: 5173,
      strictPort: true,
      proxy: {
        [route('/api')]: apiProxy,
        [route('/health')]: apiProxy
      }
    },
    build: {
      // Vite has one global warning threshold. The build plugin above keeps
      // every ordinary chunk under 800 kB and permits only Mermaid's verified
      // lazy ELK renderer to reach the larger, explicit ceiling.
      chunkSizeWarningLimit: 1600,
      rollupOptions: {
        input: ['index.html', 'topology-style-options.html'],
        output: {
          manualChunks(id) {
            if (!id.includes('/node_modules/')) return undefined;
            // Mermaid already exposes diagram renderers through dynamic
            // imports. Leave its graph to Rollup so a flowchart does not pull
            // every optional diagram type into one browser chunk.
            if (mermaidPackagePattern.test(id)) return undefined;
            if (id.includes('/node_modules/highlight.js/'))
              return 'vendor-highlight';
            if (id.includes('/node_modules/marked/')) return 'vendor-markdown';
            if (id.includes('/node_modules/lucide-svelte/'))
              return 'vendor-icons';
            if (id.includes('/node_modules/simple-icons/'))
              return 'vendor-brands';
            return 'vendor';
          }
        }
      }
    },
    test: {
      environment: 'jsdom',
      include: ['src/**/*.test.ts']
    }
  };
});
