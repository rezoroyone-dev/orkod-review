/**
 * Tests for NotificationService
 * Covers notification functionality
 */
import NotificationService from '@/services/NotificationService';
import { useAppStore } from '@/stores/app';
import { createPinia, setActivePinia } from 'pinia';
import { beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { getAdminUser } from './testAuth';
import SuperUser from '@/interfaces/SuperUser';

describe('NotificationService', () => {

  let adminUser: SuperUser | null = null;

  beforeAll(async () => {
    adminUser = await getAdminUser();
    if (adminUser?.token) {
      localStorage.setItem('superUser', JSON.stringify(adminUser));
    }
  }, 30_000);

  beforeEach(() => {
    setActivePinia(createPinia());
    process.env.VITE_API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9092';
  });

  describe('getNotificationsList', () => {
    it('should return list of schedules for today', async () => {
      const notifications = await NotificationService.getNotificationsList();
      
      expect(Array.isArray(notifications)).toBe(true);
    });

    it('should return schedules with expected structure', async () => {
      const notifications = await NotificationService.getNotificationsList();
      
      if (notifications.length > 0) {
        const schedule = notifications[0];
        expect(schedule).toHaveProperty('id');
        expect(schedule).toHaveProperty('title');
        expect(schedule).toHaveProperty('start');
        expect(schedule).toHaveProperty('end');
      }
    });
  });

  describe('updateNotificationsList', () => {
    it('should update app store with notifications', async () => {
      const appStore = useAppStore();
      
      await NotificationService.updateNotificationsList(appStore);
      
      // The store should have a notification list set
      expect(Array.isArray(appStore.notificationList)).toBe(true);
    });
  });
});
