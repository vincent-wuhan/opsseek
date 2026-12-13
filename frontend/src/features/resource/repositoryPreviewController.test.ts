import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  createRepositoryPreviewController,
  type RepositoryPreviewCallbacks,
  type RepositoryPreviewPayload,
  type RepositoryRevisionCallbacks
} from './repositoryPreviewController';
import type { RepositoryBranchRevision } from './repositoryPreview';

function deferred<T>() {
  let resolve = (_value: T) => {};
  let reject = (_reason?: unknown) => {};
  const promise = new Promise<T>((resolvePromise, rejectPromise) => {
    resolve = resolvePromise;
    reject = rejectPromise;
  });
  return { promise, resolve, reject };
}

function previewCallbacks(): RepositoryPreviewCallbacks {
  return {
    onStart: vi.fn(),
    onSuccess: vi.fn(),
    onError: vi.fn(),
    onFinish: vi.fn()
  };
}

function revisionCallbacks(): RepositoryRevisionCallbacks {
  return {
    onStart: vi.fn(),
    onSuccess: vi.fn(),
    onError: vi.fn(),
    onFinish: vi.fn()
  };
}

describe('repository preview controller', () => {
  afterEach(() => vi.useRealTimers());

  it('ignores stale preview responses and only finishes the latest request', async () => {
    const controller = createRepositoryPreviewController();
    const earlier = deferred<RepositoryPreviewPayload>();
    const latest = deferred<RepositoryPreviewPayload>();
    const callbacks = previewCallbacks();
    const first = controller.preview(() => earlier.promise, '', callbacks);
    const second = controller.preview(() => latest.promise, 'src', callbacks);

    earlier.resolve({ commit_id: 'old' });
    latest.resolve({ commit_id: 'new' });
    await Promise.all([first, second]);

    expect(callbacks.onSuccess).toHaveBeenCalledTimes(1);
    expect(callbacks.onSuccess).toHaveBeenCalledWith(
      { commit_id: 'new' },
      'src'
    );
    expect(callbacks.onFinish).toHaveBeenCalledTimes(1);
    expect(callbacks.onError).not.toHaveBeenCalled();
  });

  it('debounces revision lookups and discards a stale in-flight result', async () => {
    vi.useFakeTimers();
    const controller = createRepositoryPreviewController();
    const earlier = deferred<RepositoryBranchRevision[]>();
    const callbacks = revisionCallbacks();
    const loadFirst = vi.fn(() => earlier.promise);
    const loadLatest = vi.fn(async () => [
      { branch: 'main', commits: ['new'], is_default: true }
    ]);

    controller.scheduleRevisions(loadFirst, callbacks, 10);
    await vi.advanceTimersByTimeAsync(10);
    controller.scheduleRevisions(loadLatest, callbacks, 10);
    await vi.advanceTimersByTimeAsync(10);
    earlier.resolve([]);
    await Promise.resolve();

    expect(loadFirst).toHaveBeenCalledTimes(1);
    expect(loadLatest).toHaveBeenCalledTimes(1);
    expect(callbacks.onSuccess).toHaveBeenCalledTimes(1);
    expect(callbacks.onSuccess).toHaveBeenCalledWith([
      { branch: 'main', commits: ['new'], is_default: true }
    ]);
    expect(callbacks.onFinish).toHaveBeenCalledTimes(1);
  });

  it('cancels pending revision lookups when the workflow is reset', async () => {
    vi.useFakeTimers();
    const controller = createRepositoryPreviewController();
    const callbacks = revisionCallbacks();
    const load = vi.fn(async () => []);
    controller.scheduleRevisions(load, callbacks, 20);
    controller.cancel();
    await vi.advanceTimersByTimeAsync(30);

    expect(load).not.toHaveBeenCalled();
    expect(callbacks.onSuccess).not.toHaveBeenCalled();
  });

  it('debounces multiple edits into one revision lookup', async () => {
    vi.useFakeTimers();
    const controller = createRepositoryPreviewController();
    const callbacks = revisionCallbacks();
    const first = vi.fn(async () => []);
    const latest = vi.fn(async () => []);
    controller.scheduleRevisions(first, callbacks, 20);
    await vi.advanceTimersByTimeAsync(10);
    controller.scheduleRevisions(latest, callbacks, 20);
    await vi.advanceTimersByTimeAsync(20);

    expect(first).not.toHaveBeenCalled();
    expect(latest).toHaveBeenCalledTimes(1);
    expect(callbacks.onFinish).toHaveBeenCalledTimes(1);
  });

  it('aborts requests on reset and suppresses late errors and completion', async () => {
    vi.useFakeTimers();
    const controller = createRepositoryPreviewController();
    const preview = deferred<RepositoryPreviewPayload>();
    const revisions = deferred<RepositoryBranchRevision[]>();
    const previewState = previewCallbacks();
    const revisionState = revisionCallbacks();
    const loadPreview = vi.fn((_signal: AbortSignal) => preview.promise);
    const loadRevisions = vi.fn((_signal: AbortSignal) => revisions.promise);
    const pending = controller.preview(loadPreview, '', previewState);
    controller.scheduleRevisions(loadRevisions, revisionState, 10);
    await vi.advanceTimersByTimeAsync(10);
    controller.cancel();

    expect(loadPreview.mock.calls[0][0].aborted).toBe(true);
    expect(loadRevisions.mock.calls[0][0].aborted).toBe(true);
    preview.reject(new Error('late preview error'));
    revisions.reject(new Error('late revision error'));
    await pending;
    await vi.advanceTimersByTimeAsync(0);

    expect(previewState.onError).not.toHaveBeenCalled();
    expect(previewState.onFinish).not.toHaveBeenCalled();
    expect(revisionState.onError).not.toHaveBeenCalled();
    expect(revisionState.onFinish).not.toHaveBeenCalled();
  });

  it('reports a failed preview and allows a successful retry', async () => {
    const controller = createRepositoryPreviewController();
    const callbacks = previewCallbacks();
    const failure = new Error('unavailable');
    await controller.preview(
      async () => {
        throw failure;
      },
      '',
      callbacks
    );
    await controller.preview(
      async () => ({ commit_id: 'retry' }),
      '',
      callbacks
    );

    expect(callbacks.onError).toHaveBeenCalledExactlyOnceWith(failure);
    expect(callbacks.onSuccess).toHaveBeenCalledExactlyOnceWith(
      { commit_id: 'retry' },
      ''
    );
    expect(callbacks.onFinish).toHaveBeenCalledTimes(2);
  });
});
