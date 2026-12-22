/**
 * Knowing that the document is on its way out.
 *
 * WebKit cancels a page's requests as soon as it starts loading the document
 * that replaces it (a reload, a typed address, another product's link), and
 * reports each as a failure. The page is still on screen until the new
 * document answers, so what failed then is not an error to show the operator.
 */

/**
 * How long a departure is believed. A page can outlive one, when the operator
 * presses Stop or the link was a download, and no event says so; after this,
 * a failure is a failure again.
 */
export const DEPARTURE_MS = 30_000;

/** Between attempts to load a chunk that a departure cancelled. */
export const DEPARTURE_RETRY_MS = 1_000;

let leavingUntil = 0;

window.addEventListener('beforeunload', () => {
  leavingUntil = Date.now() + DEPARTURE_MS;
});

/** True while the browser is replacing this document. */
export function isLeaving(): boolean {
  return Date.now() < leavingUntil;
}

/**
 * Loads a page's chunk. One a departure cancelled is asked for again, so the
 * page keeps its loading state until it is gone, and opens if it stays.
 */
export async function loadChunk<T>(load: () => Promise<T>): Promise<T> {
  for (;;) {
    try {
      return await load();
    } catch (error) {
      if (!isLeaving()) throw error;
      await new Promise((resolve) => setTimeout(resolve, DEPARTURE_RETRY_MS));
    }
  }
}
