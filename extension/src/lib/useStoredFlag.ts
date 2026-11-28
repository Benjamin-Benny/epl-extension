import { useCallback, useEffect, useState } from 'react';
import { browser } from 'wxt/browser';

/**
 * A boolean UI preference kept in storage.local. Starts at `initial` and switches to
 * the stored value once read; if storage is unavailable it just isn't remembered.
 */
export function useStoredFlag(
  key: string,
  initial: boolean,
): [boolean, (value: boolean) => void] {
  const [value, setValue] = useState(initial);

  useEffect(() => {
    let active = true;
    void (async () => {
      try {
        const stored = (await browser.storage.local.get(key))[key];
        if (active && typeof stored === 'boolean') setValue(stored);
      } catch {
        // No storage (e.g. a plain web page in tests): keep the initial value.
      }
    })();
    return () => {
      active = false;
    };
  }, [key]);

  const update = useCallback(
    (next: boolean) => {
      setValue(next);
      void (async () => {
        try {
          await browser.storage.local.set({ [key]: next });
        } catch {
          // Not remembered across tabs; the toggle still works for this one.
        }
      })();
    },
    [key],
  );

  return [value, update];
}
