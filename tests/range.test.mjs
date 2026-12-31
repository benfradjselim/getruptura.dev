// Byte ranges for the videos: without them Safari does not play a video.
import test from 'node:test';
import assert from 'node:assert/strict';
import { onRequest } from '../functions/_middleware.js';

const ask = (range, { path = '/media/a.mp4', status = 200, headers = {}, method = 'GET' } = {}) => onRequest({
  request: new Request('https://example.test' + path, { method, headers: { ...(range ? { Range: range } : {}), ...headers } }),
  next: async () => new Response(status === 200 ? '0123456789' : null, { status, headers: { ETag: '"v1"', 'Cache-Control': 'public, max-age=9', 'Content-Type': 'video/mp4' } }),
});

for (const [range, body, contentRange] of [
  ['bytes=0-1', '01', 'bytes 0-1/10'], ['bytes=4-', '456789', 'bytes 4-9/10'],
  ['bytes=-3', '789', 'bytes 7-9/10'], ['bytes=8-99', '89', 'bytes 8-9/10'],
]) test(`answers ${range} with the part asked for`, async () => {
  const response = await ask(range);
  assert.equal(response.status, 206);
  assert.equal(response.headers.get('content-range'), contentRange);
  assert.equal(response.headers.get('content-length'), String(body.length));
  assert.equal(response.headers.get('cache-control'), 'public, max-age=9');
  assert.equal(await response.text(), body);
});

test('refuses a range past the end', async () => {
  const response = await ask('bytes=10-');
  assert.equal(response.status, 416);
  assert.equal(response.headers.get('content-range'), 'bytes */10');
});

test('sends the whole file without a range, with several ranges, or when the file changed', async () => {
  for (const response of [await ask(), await ask('bytes=0-1,4-5'), await ask('bytes=-'), await ask('bytes=0-1', { headers: { 'If-Range': '"old"' } })]) {
    assert.equal(response.status, 200);
    assert.equal(response.headers.get('accept-ranges'), 'bytes');
    assert.equal(await response.text(), '0123456789');
  }
});

test('leaves other files, other methods and other statuses alone', async () => {
  for (const [options, status] of [[{ path: '/live/results.json' }, 200], [{ status: 304 }, 304], [{ status: 404 }, 404], [{ method: 'HEAD' }, 200]]) {
    const response = await ask('bytes=0-1', options);
    assert.equal(response.status, status);
    assert.equal(response.headers.get('content-range'), null);
  }
});
