export const TEST_ADMIN_USERNAME = process.env.TEST_ADMIN_USERNAME || 'admin';
export const TEST_ADMIN_PASSWORD = process.env.TEST_ADMIN_PASSWORD || '';

export function hasTestAdminCredentials(): boolean {
  return TEST_ADMIN_PASSWORD.length > 0;
}
