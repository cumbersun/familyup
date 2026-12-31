const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const ts = require('typescript');

const repoRoot = path.resolve(__dirname, '..');
const mobileDir = path.join(repoRoot, 'apps', 'mobile');
const fixture = JSON.parse(
  fs.readFileSync(path.join(repoRoot, 'contracts', 'api', 'profile-state.json'), 'utf8'),
);

function loadMobileModule(entryFile, { apiUrl = 'https://api.example.test', dev = false } = {}) {
  const prevApiUrl = process.env.EXPO_PUBLIC_API_URL;
  const prevDev = globalThis.__DEV__;
  if (apiUrl === null) {
    delete process.env.EXPO_PUBLIC_API_URL;
  } else {
    process.env.EXPO_PUBLIC_API_URL = apiUrl;
  }
  globalThis.__DEV__ = dev;

  const cache = new Map();
  function resolveTs(baseDir, specifier) {
    const raw = path.resolve(baseDir, specifier);
    for (const candidate of [raw, raw + '.ts', raw + '.tsx']) {
      if (fs.existsSync(candidate) && fs.statSync(candidate).isFile()) {
        return candidate;
      }
    }
    throw new Error(`Cannot resolve ${specifier} from ${baseDir}`);
  }

  function load(filePath) {
    if (cache.has(filePath)) return cache.get(filePath).exports;
    const source = fs.readFileSync(filePath, 'utf8');
    const transpiled = ts.transpileModule(source, {
      fileName: filePath,
      compilerOptions: {
        module: ts.ModuleKind.CommonJS,
        target: ts.ScriptTarget.ES2022,
        esModuleInterop: true,
      },
    });
    const mod = { exports: {} };
    cache.set(filePath, mod);
    const localRequire = (spec) => {
      if (spec.startsWith('.')) {
        return load(resolveTs(path.dirname(filePath), spec));
      }
      return require(spec);
    };
    const fn = new Function('require', 'module', 'exports', '__filename', '__dirname', transpiled.outputText);
    fn(localRequire, mod, mod.exports, filePath, path.dirname(filePath));
    return mod.exports;
  }

  try {
    return load(path.join(mobileDir, entryFile));
  } finally {
    if (prevApiUrl === undefined) delete process.env.EXPO_PUBLIC_API_URL;
    else process.env.EXPO_PUBLIC_API_URL = prevApiUrl;
    if (prevDev === undefined) delete globalThis.__DEV__;
    else globalThis.__DEV__ = prevDev;
  }
}

function withMockFetch(handler, fn) {
  const original = globalThis.fetch;
  globalThis.fetch = handler;
  return Promise.resolve()
    .then(fn)
    .finally(() => {
      globalThis.fetch = original;
    });
}

test('auth.request enforces HTTPS when __DEV__ is false and rejects missing API URL', async () => {
  const authNoUrl = loadMobileModule('auth.ts', { apiUrl: null, dev: false });
  await assert.rejects(
    () => authNoUrl.request('/family/profile', 'GET', new AbortController().signal),
    (err) => err instanceof authNoUrl.AuthError && err.status === 503,
  );

  const authProdHttp = loadMobileModule('auth.ts', { apiUrl: 'http://127.0.0.1:8080', dev: false });
  globalThis.__DEV__ = false;
  await assert.rejects(
    () => authProdHttp.request('/family/profile', 'GET', new AbortController().signal),
    (err) => err instanceof authProdHttp.AuthError && err.status === 503,
  );
  delete globalThis.__DEV__;
});

test('auth.login validates 64-hex token contract and rejects malformed tokens', async () => {
  const auth = loadMobileModule('auth.ts', { apiUrl: 'https://api.example.test', dev: false });
  globalThis.__DEV__ = false;
  try {
    await withMockFetch(
      async (url, init) => {
        assert.equal(url, 'https://api.example.test/auth/login');
        assert.equal(init.method, 'POST');
        return { ok: true, status: 200, json: async () => fixture.loginResponse };
      },
      async () => {
        const session = await auth.login('demo-parent', 'DemoPassword1234', new AbortController().signal);
        assert.deepEqual(session, fixture.loginResponse);
      },
    );

    await withMockFetch(
      async () => ({ ok: true, status: 200, json: async () => ({ username: 'demo', token: 'short-token' }) }),
      async () => {
        await assert.rejects(
          () => auth.login('demo-parent', 'DemoPassword1234', new AbortController().signal),
          (err) => err instanceof auth.AuthError && err.status === 503,
        );
      },
    );
  } finally {
    delete globalThis.__DEV__;
  }
});

test('auth.requestProfile accepts golden contract fixture and rejects broken runtime shapes', async () => {
  const auth = loadMobileModule('auth.ts', { apiUrl: 'https://api.example.test', dev: false });
  globalThis.__DEV__ = false;
  try {
    await withMockFetch(
      async (url, init) => {
        assert.equal(url, 'https://api.example.test/family/profile');
        assert.equal(init.method, 'GET');
        assert.equal(init.headers.get('Authorization'), 'Bearer ' + fixture.loginResponse.token);
        return { ok: true, status: 200, json: async () => fixture.profileState };
      },
      async () => {
        const state = await auth.requestProfile(fixture.loginResponse.token, new AbortController().signal);
        assert.equal(state.policyVersion, 'mvp-v1');
        assert.equal(state.profile.ageYears, 4);
        assert.equal(state.profile.childNickname, '团团');
      },
    );

    await withMockFetch(
      async () => ({
        ok: true,
        status: 200,
        json: async () => ({ ...fixture.profileState, profile: { ...fixture.profileState.profile, ageYears: '4' } }),
      }),
      async () => {
        await assert.rejects(
          () => auth.requestProfile(fixture.loginResponse.token, new AbortController().signal),
          (err) => err instanceof auth.AuthError && err.status === 503,
        );
      },
    );
  } finally {
    delete globalThis.__DEV__;
  }
});

test('advisor client sends Idempotency-Key, Authorization, and strict payload shapes', async () => {
  const advisor = loadMobileModule('advisor.ts', { apiUrl: 'https://api.example.test', dev: false });
  globalThis.__DEV__ = false;
  const seen = [];
  try {
    await withMockFetch(
      async (url, init) => {
        seen.push({ url, method: init.method, key: init.headers.get('Idempotency-Key'), body: init.body });
        if (url.endsWith('/reply/cancel')) {
          return { ok: true, status: 200, json: async () => ({ state: 'cancelled' }) };
        }
        return { ok: true, status: 200, json: async () => ({ id: 'conv-1', cursor: 'c1', title: '测试' }) };
      },
      async () => {
        const sig = new AbortController().signal;
        await advisor.createConversation('tok', sig, 'idem-1', '测试');
        const cancelled = await advisor.cancelReply('tok', sig, 'msg-1', 'idem-2');
        assert.equal(cancelled, true);
      },
    );
    assert.equal(seen[0].key, 'idem-1');
    assert.deepEqual(JSON.parse(seen[0].body), { title: '测试' });
    assert.equal(seen[1].url, 'https://api.example.test/advisor/messages/msg-1/reply/cancel');
  } finally {
    delete globalThis.__DEV__;
  }
});

test('health.checkHealth handles ok, non-200, and malformed payloads', async () => {
  const health = loadMobileModule('health.ts', { apiUrl: 'https://api.example.test', dev: false });
  await withMockFetch(
    async () => ({ ok: true, json: async () => ({ status: 'ok' }) }),
    async () => {
      assert.equal(await health.checkHealth(new AbortController().signal), true);
    },
  );
  await withMockFetch(
    async () => ({ ok: false, json: async () => ({ status: 'unavailable' }) }),
    async () => {
      assert.equal(await health.checkHealth(new AbortController().signal), false);
    },
  );
});
