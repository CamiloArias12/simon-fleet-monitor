// API client errors. NetworkError: never reached the API (keep cache, retry). ApiError: depends on the status.
export type NetworkError = Error & { name: 'NetworkError' };

export type ApiError = Error & {
  name: 'ApiError';
  status: number;
  details?: Record<string, string>;
};

export function networkError(cause: unknown): NetworkError {
  return Object.assign(new Error('Network error', { cause }), { name: 'NetworkError' as const });
}

export function apiError(status: number, message: string, details?: Record<string, string>): ApiError {
  return Object.assign(new Error(message), { name: 'ApiError' as const, status, details });
}

export function isNetworkError(err: unknown): err is NetworkError {
  return err instanceof Error && err.name === 'NetworkError';
}

export function isApiError(err: unknown): err is ApiError {
  return err instanceof Error && err.name === 'ApiError';
}

export function isRetryable(err: unknown): boolean {
  if (isNetworkError(err)) return true;
  return isApiError(err) && (err.status === 429 || err.status >= 500);
}
