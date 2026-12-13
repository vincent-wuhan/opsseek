import type {
  RepositoryBranchRevision,
  RepositoryPreviewEntry
} from './repositoryPreview';

export type RepositoryPreviewPayload = {
  entries?: RepositoryPreviewEntry[];
  branches?: RepositoryBranchRevision[];
  default_branch?: string;
  commit_id?: string;
};

export type RepositoryPreviewCallbacks = {
  onStart: (directory: string) => void;
  onSuccess: (data: RepositoryPreviewPayload, directory: string) => void;
  onError: (error: unknown) => void;
  onFinish: () => void;
};

export type RepositoryRevisionCallbacks = {
  onStart: () => void;
  onSuccess: (revisions: RepositoryBranchRevision[]) => void;
  onError: () => void;
  onFinish: () => void;
};

export function createRepositoryPreviewController() {
  let previewController: AbortController | null = null;
  let revisionController: AbortController | null = null;
  let revisionTimer: ReturnType<typeof setTimeout> | null = null;

  async function preview(
    load: (signal: AbortSignal) => Promise<RepositoryPreviewPayload>,
    directory: string,
    callbacks: RepositoryPreviewCallbacks
  ) {
    cancelPreview();
    const controller = new AbortController();
    previewController = controller;
    callbacks.onStart(directory);
    try {
      const data = await load(controller.signal);
      if (!controller.signal.aborted) callbacks.onSuccess(data, directory);
    } catch (error) {
      if (!controller.signal.aborted) callbacks.onError(error);
    } finally {
      if (!controller.signal.aborted) {
        previewController = null;
        callbacks.onFinish();
      }
    }
  }

  function scheduleRevisions(
    load: (signal: AbortSignal) => Promise<RepositoryBranchRevision[]>,
    callbacks: RepositoryRevisionCallbacks,
    delay = 400
  ) {
    cancelRevisions();
    const controller = new AbortController();
    revisionController = controller;
    callbacks.onStart();
    revisionTimer = setTimeout(async () => {
      revisionTimer = null;
      try {
        const revisions = await load(controller.signal);
        if (!controller.signal.aborted) callbacks.onSuccess(revisions);
      } catch {
        if (!controller.signal.aborted) callbacks.onError();
      } finally {
        if (!controller.signal.aborted) {
          revisionController = null;
          callbacks.onFinish();
        }
      }
    }, delay);
  }

  function cancelPreview() {
    previewController?.abort();
    previewController = null;
  }

  function cancelRevisions() {
    revisionController?.abort();
    revisionController = null;
    if (revisionTimer !== null) clearTimeout(revisionTimer);
    revisionTimer = null;
  }

  function cancel() {
    cancelPreview();
    cancelRevisions();
  }

  return { preview, scheduleRevisions, cancelPreview, cancelRevisions, cancel };
}
