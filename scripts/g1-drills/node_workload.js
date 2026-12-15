// G1 real-workload drill: Node.js checks run inside a sandbox.
// Prints key=value lines (ok / fail:<code>) only. No network beyond loopback.
// Usage: node /g1/node_workload.js PREFIX
'use strict';
const fs = require('fs');
const fsp = require('fs/promises');
const path = require('path');
const os = require('os');
const cp = require('child_process');
const http = require('http');
const { Worker } = require('worker_threads');

const P = process.argv[2] || 'node';
const out = (k, v) => console.log(`${P}_${k}=${v}`);
const code = (e) => (e && (e.code || e.name)) || 'error';

async function check(name, fn) {
  try { await fn(); out(name, 'ok'); } catch (e) { out(name, `fail:${code(e)}`); }
}

(async () => {
  out('uv_use_io_uring_env', process.env.UV_USE_IO_URING || 'unset');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'nw-'));

  await check('fs_burst', async () => {
    const n = 300;
    await Promise.all(Array.from({ length: n }, (_, i) =>
      fsp.writeFile(path.join(dir, `f${i}`), `payload-${i}`.repeat(64))));
    const back = await Promise.all(Array.from({ length: n }, (_, i) =>
      fsp.readFile(path.join(dir, `f${i}`), 'utf8')));
    if (!back.every((s, i) => s === `payload-${i}`.repeat(64))) throw new Error('mismatch');
    const st = await Promise.all(back.map((_, i) => fsp.stat(path.join(dir, `f${i}`))));
    if (st.length !== n) throw new Error('stat');
    await Promise.all(back.map((_, i) => fsp.unlink(path.join(dir, `f${i}`))));
  });

  await check('fs_stream_copy', async () => {
    const a = path.join(dir, 'big'), b = path.join(dir, 'big2');
    fs.writeFileSync(a, Buffer.alloc(8 * 1024 * 1024, 7));
    await new Promise((res, rej) => fs.createReadStream(a).pipe(fs.createWriteStream(b))
      .on('finish', res).on('error', rej));
    if (fs.statSync(b).size !== 8 * 1024 * 1024) throw new Error('size');
  });

  await check('fs_watch', async () => {
    const w = fs.watch(dir);
    const got = new Promise((res, rej) => { w.once('change', res); setTimeout(() => rej(new Error('timeout')), 3000); });
    fs.writeFileSync(path.join(dir, 'watched'), 'x');
    try { await got; } finally { w.close(); }
  });

  await check('child_process_exec', async () => {
    const r = cp.execFileSync('sh', ['-c', 'echo hi | tr a-z A-Z'], { encoding: 'utf8' });
    if (r.trim() !== 'HI') throw new Error('output');
  });

  await check('child_process_spawn_node', async () => {
    const r = cp.spawnSync(process.execPath, ['-e', 'process.stdout.write(String(6*7))'], { encoding: 'utf8' });
    if (r.status !== 0 || r.stdout !== '42') throw new Error('child');
  });

  await check('worker_threads', async () => {
    const v = await new Promise((res, rej) => {
      const w = new Worker('const {parentPort}=require("worker_threads"); parentPort.postMessage(2**10)', { eval: true });
      w.once('message', res); w.once('error', rej);
    });
    if (v !== 1024) throw new Error('value');
  });

  await check('http_loopback', async () => {
    const srv = http.createServer((q, r) => r.end('pong'));
    await new Promise((res, rej) => srv.listen(0, '127.0.0.1', res).on('error', rej));
    const { port } = srv.address();
    try {
      const body = await new Promise((res, rej) => http.get({ host: '127.0.0.1', port }, (r) => {
        let s = ''; r.on('data', (c) => (s += c)); r.on('end', () => res(s));
      }).on('error', rej));
      if (body !== 'pong') throw new Error('body');
    } finally { srv.close(); }
  });

  await check('crypto_random', async () => {
    const c = require('crypto');
    if (c.randomBytes(32).length !== 32) throw new Error('len');
    await new Promise((res, rej) => c.scrypt('pw', 'salt', 32, (e) => (e ? rej(e) : res())));
  });

  // Did libuv actually open an io_uring instance? Look for its anon inode.
  try {
    const fds = fs.readdirSync('/proc/self/fd');
    const ring = fds.some((f) => { try { return fs.readlinkSync(`/proc/self/fd/${f}`).includes('io_uring'); } catch { return false; } });
    out('io_uring_fd_present', ring ? 'yes' : 'no');
  } catch (e) { out('io_uring_fd_present', `unknown:${code(e)}`); }

  fs.rmSync(dir, { recursive: true, force: true });
})().catch((e) => { out('harness', `fail:${code(e)}`); process.exitCode = 1; });
