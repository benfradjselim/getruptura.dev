// GET /live/results.json: the public copy of the demo results, read from R2.
// The bucket stays private; the binding is LIVE_BUCKET. _headers does not apply to functions.
const KEY = 'live/results.json';
const HEADERS = {
  'Content-Type': 'application/json; charset=utf-8',
  'Cache-Control': 'public, max-age=30',
  'X-Content-Type-Options': 'nosniff',
  'Content-Security-Policy': "default-src 'none'; frame-ancestors 'none'",
  'Strict-Transport-Security': 'max-age=31536000; includeSubDomains',
};
const reply = (body, status) => new Response(body, { status, headers: { ...HEADERS, ...(status === 200 ? {} : { 'Cache-Control': 'no-store' }) } });

export async function onRequestGet({ env }) {
  if (!env.LIVE_BUCKET) return reply('{"error":"not configured"}', 404);
  try {
    const object = await env.LIVE_BUCKET.get(KEY);
    return object ? reply(object.body, 200) : reply('{"error":"no results"}', 404);
  } catch (error) {
    console.error('live results: R2 read failed', error);
    return reply('{"error":"unavailable"}', 503);
  }
}
