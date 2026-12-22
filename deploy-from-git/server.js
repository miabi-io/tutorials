const http = require('node:http');

const port = Number(process.env.MIABI_PORT || process.env.PORT || 8080);
const env = (name) => process.env[name] || 'unknown';
const escape = (s) => String(s).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);

function page() {
  const commit = env('MIABI_COMMIT').slice(0, 7);
  const rows = [
    ['Branch', env('MIABI_BRANCH')],
    ['Commit', commit],
    ['Release', env('MIABI_RELEASE')],
    ['Node.js', process.version],
  ];
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Built from Git</title>
<style>
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #0f172a; color: #e2e8f0;
         font: 18px/1.5 system-ui, -apple-system, Segoe UI, sans-serif; }
  main { width: min(560px, 90vw); }
  h1 { font-size: 44px; margin: 0 0 8px; color: #fff; }
  p { margin: 0 0 28px; color: #94a3b8; }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 10px 24px; margin: 0; padding: 24px 28px;
       background: #1e293b; border-radius: 12px; }
  dt { color: #94a3b8; }
  dd { margin: 0; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #5eead4; }
</style>
</head>
<body>
<main>
  <h1>Built from Git</h1>
  <p>No Dockerfile, no CI. Miabi cloned this folder and built it with buildpacks.</p>
  <dl>${rows.map(([k, v]) => `<dt>${k}</dt><dd>${escape(v)}</dd>`).join('')}</dl>
</main>
</body>
</html>
`;
}

http
  .createServer((req, res) => {
    if (req.url === '/healthz') {
      res.writeHead(200, { 'content-type': 'text/plain' });
      return res.end('ok\n');
    }
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' });
    res.end(page());
  })
  .listen(port, () => console.log(`listening on ${port}`));
