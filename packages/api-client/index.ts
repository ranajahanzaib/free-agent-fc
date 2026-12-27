import { z } from 'zod';
const errorSchema = z.object({ error: z.string() });
export async function request<T = any>(
  path: string,
  data?: unknown,
  schema?: z.ZodType<T>,
): Promise<T> {
  const response = await fetch(
    '/api/' + path,
    data === undefined
      ? {}
      : {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data),
        },
  );
  const payload: unknown = await response.json();
  if (!response.ok) {
    const parsed = errorSchema.safeParse(payload);
    throw Error(parsed.success ? parsed.data.error : 'Request failed');
  }
  return schema ? schema.parse(payload) : (payload as T);
}
