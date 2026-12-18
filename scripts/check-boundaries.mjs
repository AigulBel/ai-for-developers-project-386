import { spawnSync } from 'node:child_process';

const rules = [
  {
    name: 'backend/internal/policy не импортирует api/server/db/pgx',
    args: ['-nE', 'internal/(api|server|db)|pgx', '--', 'backend/internal/policy'],
  },
  {
    name: 'backend/internal/api не импортирует другие internal/*',
    args: ['-n', 'my-cal-app/backend/internal/', '--', 'backend/internal/api'],
  },
  {
    name: 'backend/internal/db не импортирует server/api/policy',
    args: ['-nE', 'my-cal-app/backend/internal/(server|api|policy)', '--', 'backend/internal/db'],
  },
  {
    name: 'frontend/src (кроме api/ и test/setup.ts) не импортирует generated',
    args: [
      '-nE',
      'from [\'"][^\'"]*generated',
      '--',
      'frontend/src',
      ':!frontend/src/api',
      ':!frontend/src/test/setup.ts',
    ],
  },
  {
    name: 'frontend/src/pages и layouts не вызывают fetch() и не используют api/generated',
    args: [
      '-nE',
      'fetch\\(|api/generated',
      '--',
      'frontend/src/pages',
      'frontend/src/layouts',
    ],
  },
];

const knownDebt = {
  name: 'SQL/pgx в backend/internal/server (известный долг)',
  args: [
    '-nE',
    'pgx|pool\\.|SELECT |INSERT INTO',
    '--',
    'backend/internal/server',
  ],
};

function gitGrep(rule) {
  const result = spawnSync('git', ['grep', ...rule.args], { encoding: 'utf8' });
  return result;
}

let failed = false;

for (const rule of rules) {
  const { status, stdout, stderr } = gitGrep(rule);
  if (status === 1) {
    continue;
  }
  if (status !== 0) {
    failed = true;
    console.error(`Ошибка проверки «${rule.name}» (код ${status}):`);
    console.error(stderr.trim() || stdout.trim());
    continue;
  }
  failed = true;
  console.error(`Нарушение границы: ${rule.name}`);
  console.error(stdout.trim());
}

const debt = gitGrep(knownDebt);
if (debt.status === 0) {
  console.warn(`Известный долг: ${knownDebt.name}`);
  console.warn(debt.stdout.trim());
} else if (debt.status !== 1) {
  failed = true;
  console.error(`Ошибка проверки «${knownDebt.name}» (код ${debt.status}):`);
  console.error((debt.stderr || debt.stdout).trim());
}

process.exit(failed ? 1 : 0);
