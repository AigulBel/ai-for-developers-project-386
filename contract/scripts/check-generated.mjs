import { execFileSync } from 'node:child_process';

const paths = [
  'contract/openapi.yaml',
  'frontend/src/api/generated',
  'backend/internal/api',
];

function git(args) {
  return execFileSync('git', args, { encoding: 'utf8' });
}

const unstaged = git(['diff', '--name-only', '--', ...paths]);
const untracked = git(['ls-files', '--others', '--exclude-standard', '--', ...paths]);

if (unstaged.trim() !== '' || untracked.trim() !== '') {
  console.error('Generated artifacts are out of date. Run `mise run gen` and commit the result:');
  if (unstaged.trim() !== '') {
    console.error('Modified:\n' + unstaged);
  }
  if (untracked.trim() !== '') {
    console.error('Untracked:\n' + untracked);
  }
  process.exit(1);
}
