import type { ApiClientConfig } from './types';
import { ApiError } from './types';

export async function request<T>(
  config: ApiClientConfig,
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = config.getToken();
  const res = await fetch(`${config.baseUrl}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  });

  if (!res.ok) {
    const message = await res.text();
    throw new ApiError(res.status, message.trim());
  }

  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}
