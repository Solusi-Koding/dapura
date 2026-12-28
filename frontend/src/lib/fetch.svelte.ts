import { api } from './api';

/** Loads a URL again whenever it changes, keeping the last answer on screen while reloading. */
export function resource<T>(url: () => string) {
  let data = $state<T | null>(null);
  let error = $state('');
  let loading = $state(true);
  let version = $state(0);

  $effect(() => {
    const target = url();
    version;
    let current = true;
    loading = true;
    error = '';
    api.get<T>(target)
      .then((res) => current && (data = res))
      .catch((err) => current && (error = err.message))
      .finally(() => current && (loading = false));
    return () => { current = false; };
  });

  return {
    get data() { return data; },
    get error() { return error; },
    get loading() { return loading; },
    reload: () => version++,
  };
}
