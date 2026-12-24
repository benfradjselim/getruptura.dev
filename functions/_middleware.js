// Byte ranges for the videos. Cloudflare Pages answers a Range request with the whole file,
// and Safari then refuses to play it. _routes.json sends only the videos and /live/ here.
const VIDEO = /\.(mp4|webm)$/;
const RANGE = /^bytes=(\d*)-(\d*)$/;

// First and last byte asked for, or null when the header is not a single valid range.
function parseRange(header, size) {
  const [, first, last] = RANGE.exec(header) ?? [];
  if (!first && !last) return null;
  if (!first) return { start: Math.max(0, size - Number(last)), end: size - 1 };
  return { start: Number(first), end: last ? Math.min(Number(last), size - 1) : size - 1 };
}

export async function onRequest({ request, next }) {
  const file = await next();
  if (request.method !== 'GET' || file.status !== 200 || !VIDEO.test(new URL(request.url).pathname)) return file;

  const headers = new Headers(file.headers);
  headers.set('Accept-Ranges', 'bytes');
  const asked = request.headers.get('Range'), condition = request.headers.get('If-Range');
  if (!RANGE.test(asked ?? '') || (condition && condition !== file.headers.get('ETag'))) return new Response(file.body, { headers });

  const bytes = await file.arrayBuffer(), size = bytes.byteLength, range = parseRange(asked, size);
  if (!range) return new Response(bytes, { headers });
  if (range.start >= size || range.start > range.end) {
    headers.set('Content-Range', `bytes */${size}`);
    headers.delete('Content-Length');
    return new Response(null, { status: 416, headers });
  }
  headers.set('Content-Range', `bytes ${range.start}-${range.end}/${size}`);
  headers.set('Content-Length', String(range.end - range.start + 1));
  return new Response(bytes.slice(range.start, range.end + 1), { status: 206, headers });
}
