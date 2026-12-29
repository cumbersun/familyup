const apiUrl = process.env.EXPO_PUBLIC_API_URL;

export async function checkHealth(signal: AbortSignal): Promise<boolean> {
  if (!apiUrl) {
    return false;
  }

  const response = await fetch(new URL('/healthz', apiUrl), { signal });
  if (!response.ok) {
    return false;
  }

  const body: unknown = await response.json();
  return typeof body === 'object' && body !== null &&
    'status' in body && body.status === 'ok';
}
