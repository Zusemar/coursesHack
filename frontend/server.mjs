// Статический сервер для демо без зависимостей: node server.mjs [порт]
// ES-модули не работают через file://, поэтому страницу нужно отдавать по HTTP.
import { createServer, request as httpRequest } from 'node:http';
import { request as httpsRequest } from 'node:https';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('.', import.meta.url));
const port = Number(process.argv[2] ?? process.env.PORT ?? 5173);
const host = process.env.HOST ?? '127.0.0.1';
const upstream = process.env.ITAM_API_UPSTREAM ? new URL(process.env.ITAM_API_UPSTREAM) : null;
if (upstream && !['http:', 'https:'].includes(upstream.protocol)) {
  throw new Error('ITAM_API_UPSTREAM must use HTTP or HTTPS');
}
const types = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.webp': 'image/webp',
};

function forwardAPI(client, response, url) {
  const fail = () => {
    if (response.headersSent) return response.destroy();
    response.writeHead(502, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
    response.end(JSON.stringify({ code: 'UNAVAILABLE', message: 'Сервер временно недоступен' }));
  };
  const headers = {};
  for (const name of ['accept', 'content-type', 'content-length']) {
    if (client.headers[name] !== undefined) headers[name] = client.headers[name];
  }
  const auth = client.headersDistinct?.authorization ?? client.headers.authorization;
  if (auth !== undefined) headers.authorization = auth;
  const send = upstream.protocol === 'https:' ? httpsRequest : httpRequest;
  const backend = send(new URL(url.pathname + url.search, upstream.origin), { method: client.method, headers }, result => {
    result.on('error', fail);
    response.writeHead(result.statusCode, {
      'Content-Type': result.headers['content-type'] ?? 'application/json',
      'Cache-Control': result.headers['cache-control'] ?? 'no-store',
    });
    result.pipe(response);
  });
  backend.on('error', fail);
  backend.setTimeout(10_000, () => backend.destroy(new Error('API timeout')));
  response.on('close', () => { if (!response.writableEnded) backend.destroy(); });
  client.on('error', () => backend.destroy());
  client.pipe(backend);
}

createServer(async (request, response) => {
  const url = new URL(request.url, 'http://localhost');
  if (upstream && url.pathname.startsWith('/api/')) {
    forwardAPI(request, response, url);
    return;
  }

  let pathname;
  try {
    pathname = decodeURIComponent(url.pathname);
  } catch {
    response.writeHead(400).end();
    return;
  }
  const file = normalize(join(root, pathname === '/' ? 'index.html' : pathname));
  if (!file.startsWith(root.endsWith(sep) ? root : root + sep) || file.endsWith('server.mjs')) {
    response.writeHead(403).end();
    return;
  }
  try {
    const body = await readFile(file);
    response.writeHead(200, { 'Content-Type': types[extname(file)] ?? 'application/octet-stream', 'Cache-Control': 'no-store' });
    response.end(body);
  } catch {
    response.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' }).end('Not found');
  }
}).listen(port, host, () => {
  console.log(`ITAM.Courses demo: http://${host}:${port}/`);
});
