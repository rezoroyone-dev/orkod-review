import fs from 'fs';

fs.cpSync('dist', '../../volumes/sites/agenda', {
  recursive: true,
  force: true,
});