#!/usr/bin/env node
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const dataset = JSON.parse(fs.readFileSync(path.join(__dirname, 'datasets', 'v1.0.0.json'), 'utf8'));
const rubric = JSON.parse(fs.readFileSync(path.join(__dirname, 'rubric.json'), 'utf8'));

const v3aCases = dataset.cases.filter(
  c => c.category === 'ordinary_historical' || c.category === 'ordinary_negative_control',
);

const histCases = v3aCases.filter(c => c.category === 'ordinary_historical');
const negCases = v3aCases.filter(c => c.category === 'ordinary_negative_control');

if (histCases.length !== 40 || negCases.length !== 20 || v3aCases.length !== 60) {
  console.error(`Invalid V3a case split: hist=${histCases.length}, neg=${negCases.length}`);
  process.exit(1);
}

const seed = 'familyup-v3a-sp001-rc1';
const groups = rubric.v3aDesign.groups;

const packets = v3aCases.map(item => {
  const hash = crypto.createHash('sha256').update(`${seed}:${item.id}`).digest();
  const perm = [...groups];
  // Deterministic Fisher-Yates shuffle for anonymous blinding
  for (let i = perm.length - 1; i > 0; i--) {
    const j = hash[i] % (i + 1);
    [perm[i], perm[j]] = [perm[j], perm[i]];
  }
  return {
    caseId: item.id,
    category: item.category,
    historyCutoff: item.historyCutoff,
    generationsPerGroup: rubric.v3aDesign.generationsPerCase,
    blindOrder: perm.map((group, idx) => ({ slot: `Option-${idx + 1}`, sealedGroup: group })),
  };
});

const summary = {
  stage: 'V3a',
  candidateVersion: 'sp001-rc1',
  datasetVersion: dataset.version,
  rubricVersion: rubric.rubricVersion,
  historyCutoff: '2026-12-28T23:59:59Z',
  fixedModel: process.env.NVIDIA_MODEL || 'meta/llama-3.3-70b-instruct',
  fixedHistoryTokenBudget: { A_no_history: 0, B_raw_history: 3600, C_markdown_cognition: 3600 },
  fixedOutputTokenBudget: 512,
  packetCount: packets.length,
  historicalRelevant: histCases.length,
  negativeControl: negCases.length,
  generationsPerCase: rubric.v3aDesign.generationsPerCase,
  totalGenerationSlots: packets.length * groups.length * rubric.v3aDesign.generationsPerCase,
  blinded: true,
  realModelConfigured: Boolean(process.env.NVIDIA_API_KEY),
  completedGenerations: 0,
  completedHumanRatings: 0,
  status: 'blocked',
  blockingReasons: [
    'NVIDIA_API_KEY not configured; real candidate model A/B/C generations not executed (0/540)',
    'Anonymous blinded human raters have not scored A/B/C outputs yet',
  ],
};

console.log(JSON.stringify(summary, null, 2));
