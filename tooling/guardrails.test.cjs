const assert = require('node:assert/strict');
const path = require('node:path');
const test = require('node:test');
const { ESLint } = require('eslint');
const { spawnSync } = require('node:child_process');
const { transformFileSync } = require('@babel/core');

const cwd = path.resolve(__dirname, '..');
const overrideConfigFile = path.join(cwd, 'eslint.config.mjs');
const eslint = new ESLint({ cwd, overrideConfigFile });

test('Compiler emits a React 19 cache for an inferred component', () => {
  const { code } = transformFileSync(path.join(__dirname, 'compiler-probe.jsx'), {
    babelrc: false,
    configFile: false,
    parserOpts: { plugins: ['jsx'] },
    plugins: [['babel-plugin-react-compiler', { target: '19' }]],
  });
  const cacheImport = code.match(/import \{ c as (\w+) \} from "react\/compiler-runtime"/);
  assert.ok(cacheImport);
  assert.match(code, new RegExp(`\\b${cacheImport[1]}\\(\\d+\\)`));
});

const lintCases = [
  ['rejects conditional hooks', 'export function Card({ enabled }: { enabled: boolean }) { if (enabled) useState(0); return null; }', 'react-hooks/rules-of-hooks', 2],
  ['rejects missing dependencies', 'export function Card({ value }) { useEffect(() => console.log(value), []); return null; }', 'react-hooks/exhaustive-deps', 2],
  ['rejects missing keys', 'export function Card({ rows }) { return rows.map(row => <Row value={row} />); }', '@eslint-react/no-missing-key', 2],
  ['warns on index keys', 'export function Card({ rows }) { return rows.map((row, i) => <Row key={i} value={row} />); }', '@eslint-react/no-array-index-key', 1],
  ['rejects compiler opt-outs', 'export function Card() { "use no memo"; return null; }', 'no-restricted-syntax', 2],
  ['rejects legacy compiler opt-outs', '"use no forget"; export function Card() { return null; }', 'no-restricted-syntax', 2],
  ['keeps inline suppressions ineffective', '/* eslint-disable @eslint-react/no-missing-key */\nexport function Card({ rows }) { return rows.map(row => <Row value={row} />); }', '@eslint-react/no-missing-key', 2],
];

for (const [name, source, ruleId, severity] of lintCases) {
  test(name, async () => {
    const [result] = await eslint.lintText(source, { filePath: 'guardrail-probe.tsx' });
    assert.ok(result.messages.some(message => message.ruleId === ruleId && message.severity === severity), JSON.stringify(result.messages));
  });
}

test('accepts stable keys, inline handlers and inline styles', async () => {
  const [result] = await eslint.lintText(
    'export function Card({ rows, select }: { rows: { id: string }[], select: (id: string) => void }) { return rows.map(row => <Row key={row.id} onPress={() => select(row.id)} style={{ flex: 1 }} />); }',
    { filePath: 'guardrail-probe.tsx' },
  );
  assert.deepEqual(result.messages, []);
});

test('lint command fails for errors and prints warnings without failing', () => {
  const lint = source => spawnSync(
    process.execPath,
    [path.join(cwd, 'node_modules/eslint/bin/eslint.js'), '--config', overrideConfigFile, '--stdin', '--stdin-filename', 'guardrail-probe.tsx'],
    { cwd, input: source, encoding: 'utf8' },
  );
  const missing = lint(lintCases.find(([, , ruleId]) => ruleId === '@eslint-react/no-missing-key')[1]);
  assert.equal(missing.status, 1, missing.stderr);
  assert.match(missing.stdout, /@eslint-react\/no-missing-key/);
  const index = lint(lintCases.find(([, , ruleId]) => ruleId === '@eslint-react/no-array-index-key')[1]);
  assert.equal(index.status, 0, index.stderr);
  assert.match(index.stdout, /warning.*@eslint-react\/no-array-index-key/);
});
