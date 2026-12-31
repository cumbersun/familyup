import { defineConfig, globalIgnores } from 'eslint/config';
import expoConfig from 'eslint-config-expo/flat.js';
import { fixupConfigRules } from '@eslint/compat';
import tseslint from 'typescript-eslint';
import hooks from 'eslint-plugin-react-hooks';
import react from '@eslint-react/eslint-plugin';

// Keep one instance of the plugins already registered by the root config.
const mobileConfig = fixupConfigRules(expoConfig).map(config => {
  if (!config.plugins) return config;
  const { 'react-hooks': rootHooks, '@typescript-eslint': rootTypescript, ...plugins } = config.plugins;
  return { ...config, plugins };
});

export default defineConfig(
  globalIgnores([
    '**/.expo/**',
    '**/dist/**',
    '**/coverage/**',
    // Static UI design prototypes (not runtime app code; remove if prototypes are archived out of repo)
    'docs/家庭成长原型/**',
    'docs/家庭成长原型-v2/**',
    // Vendored third-party pstack-statechart helper scripts (not FamilyUp product code; remove if externalized)
    '.agents/skills/pstack-statechart/**',
  ]),
  {
    files: ['apps/mobile/**/*.{js,ts,tsx}'],
    extends: mobileConfig,
  },
  {
    files: ['**/*.{js,jsx,cjs,mjs,ts,tsx,cts,mts}'],
    linterOptions: { noInlineConfig: true, reportUnusedDisableDirectives: 'error' },
    languageOptions: { parserOptions: { ecmaFeatures: { jsx: true } } },
    plugins: { 'react-hooks': hooks, '@eslint-react': react },
    rules: {
      ...hooks.configs.flat.recommended.rules,
      'react-hooks/rules-of-hooks': 'error',
      'react-hooks/exhaustive-deps': 'error',
      '@eslint-react/no-missing-key': 'error',
      '@eslint-react/no-array-index-key': 'warn',
      'no-restricted-syntax': [
        'error',
        {
          selector: 'ExpressionStatement:is([directive="use no memo"], [directive="use no forget"])',
          message: '修复 Compiler 诊断。确需退出时，在集中配置中申请最小范围例外。',
        },
      ],
    },
  },
  {
    files: ['**/*.{ts,tsx,cts,mts}'],
    extends: [tseslint.configs.recommended],
  },
);
