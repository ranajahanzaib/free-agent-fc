import { webEnvironmentSchema } from '@freeagent/config';
import { NextRequest } from 'next/server';
const env = webEnvironmentSchema.parse(process.env);
export const dynamic = 'force-dynamic';
async function proxy(req: NextRequest, ctx: { params: Promise<{ path: string[] }> }) {
  const { path } = await ctx.params;
  const url = env.API_URL + '/v1/' + path.map(encodeURIComponent).join('/') + req.nextUrl.search;
  const headers = new Headers();
  for (const key of ['content-type', 'cookie', 'origin', 'stripe-signature']) {
    const v = req.headers.get(key);
    if (v) headers.set(key, v);
  }
  try {
    const res = await fetch(url, {
      method: req.method,
      headers,
      body: req.method === 'GET' || req.method === 'HEAD' ? undefined : await req.arrayBuffer(),
      cache: 'no-store',
    });
    const out = new Headers();
    for (const key of ['content-type', 'set-cookie']) {
      const v = res.headers.get(key);
      if (v) out.set(key, v);
    }
    return new Response(await res.arrayBuffer(), { status: res.status, headers: out });
  } catch {
    return Response.json({ error: 'API unavailable' }, { status: 503 });
  }
}
export const GET = proxy;
export const POST = proxy;
