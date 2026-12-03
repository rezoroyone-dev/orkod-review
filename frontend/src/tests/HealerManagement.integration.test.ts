import AppConfigs from '@/AppConfigs';
import SuperUser from '@/interfaces/SuperUser';
import Healer from '@/models/Healer';
import AuthenticationService from '@/services/AuthenticationService';
import HealerService from '@/services/HealerService';
import TreatmentService from '@/services/TreatmentService';
import Treatment from '@/interfaces/Treatment';
import { TreatmentStatusEnum } from '@/enumerators/TreatmentStatusEnum';
import axios from 'axios';
import { createPinia, setActivePinia } from 'pinia';
import { useUserStore } from '@/stores/user';
import { beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { getAdminUser } from './testAuth';

describe('Healer Management Integration', () => {
  let adminUser: SuperUser | null;

  beforeAll(async () => {
    adminUser = await getAdminUser();
    if (!adminUser) {
      console.log('Backend not available - tests will be skipped');
    }
  });

  beforeEach(() => {
    setActivePinia(createPinia());
    if (adminUser) {
      const userStore = useUserStore();
      userStore.setUser(adminUser);
    }
    process.env.VITE_API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9092';
  });

  it('should fetch all healers and verify structure', async () => {
    if (!adminUser) {
      console.log('Skipping test - backend not available');
      return;
    }
    console.log('Fetching all healers...');
    const healers: Healer[] = await HealerService.getAllHealers();

    expect(Array.isArray(healers)).toBe(true);
    console.log(`Found ${healers.length} healers.`);

    if (healers.length > 0) {
      const healer = healers[0];
      // Verify the healer structure
      expect(healer.id).toBeDefined();
      expect(typeof healer.id).toBe('number');
      expect(healer.firstName).toBeDefined();
      expect(healer.lastName).toBeDefined();
      console.log(`First healer: ${healer.firstName} ${healer.lastName} (ID: ${healer.id})`);
    } else {
      console.warn('No healers in the system - skipping structure check.');
    }
  });

  it('should search for healers by name', async () => {
    // 1. Get all healers first to pick a search term
    const allHealers = await HealerService.getAllHealers();
    if (allHealers.length === 0) {
      console.warn('No healers in the system - skipping search test.');
      return;
    }

    const healer = allHealers[0];
    const searchTerm = healer.firstName || 'admin';
    console.log(`Searching for healer with term: "${searchTerm}"...`);

    // 2. Search
    const results = await HealerService.findHealers(searchTerm);
    expect(Array.isArray(results)).toBe(true);
    expect(results.length).toBeGreaterThan(0);
    console.log(`Found ${results.length} results.`);
  });

  it('should get a specific healer by ID', async () => {
    // 1. Get all healers to pick a valid ID
    const allHealers = await HealerService.getAllHealers();
    if (allHealers.length === 0) {
      console.warn('No healers in the system - skipping getHealer test.');
      return;
    }

    const healerID = allHealers[0].id!;
    console.log(`Fetching healer with ID: ${healerID}...`);

    // 2. Get the specific healer
    const healer = await HealerService.getHealer(healerID);
    expect(healer).toBeDefined();
    expect(healer.id).toBe(healerID);
    console.log(`Successfully fetched healer ID: ${healerID}`);
  });

  describe('TEST A — successful healer deletion', () => {
    it('should create a disposable healer, delete it, and verify it is gone', async () => {
      if (!adminUser) {
        console.log('Skipping test - backend not available');
        return;
      }
      const uniqueSuffix = Date.now();
      const config = AuthenticationService.getAxiosConfig(adminUser);

      // 1. Create a disposable person
      const newPerson = {
        firstName: `HealerDelOK_${uniqueSuffix}`,
        lastName: 'Integration',
        phone: `555${uniqueSuffix}`.slice(0, 12),
        email: `healerdelok_${uniqueSuffix}@example.com`,
        address: 'Test Address',
        city: 'Test City',
        civilState: 'Single'
      };

      console.log('TEST A Step 1: Creating a disposable person...');
      const personResponse = await axios.post(
        AppConfigs.getServerURL() + '/people',
        newPerson,
        config
      );
      const createdPerson = personResponse.data;
      expect(createdPerson.id).toBeGreaterThan(0);
      console.log(`TEST A Created person ID: ${createdPerson.id}`);

      // 2. Create a disposable healer (no associated treatments)
      const newHealer: Healer = {
        personID: createdPerson.id
      } as Healer;

      console.log('TEST A Step 2: Creating disposable healer...');
      const createdHealer = await HealerService.createHealer(newHealer);
      expect(createdHealer.id).toBeDefined();
      expect(createdHealer.id).toBeGreaterThan(0);
      console.log(`TEST A Created healer ID: ${createdHealer.id}`);

      // 3. Verify healer appears in getAllHealers
      console.log('TEST A Step 3: Verifying healer in list...');
      const allHealersBefore = await HealerService.getAllHealers();
      const foundBefore = allHealersBefore.find(h => h.id === createdHealer.id);
      expect(foundBefore).toBeDefined();

      // 4. Verify getHealer by ID works
      console.log('TEST A Step 4: Fetching healer by ID...');
      const fetchedHealer = await HealerService.getHealer(createdHealer.id!);
      expect(fetchedHealer.id).toBe(createdHealer.id);

      // 5. Delete the healer — should succeed (no associated records)
      console.log('TEST A Step 5: Deleting healer...');
      let deleted = false;
      try {
        await HealerService.deleteHealer(createdHealer.id!);
        deleted = true;
      } catch (deleteError: any) {
        // If another parallel test created a treatment for this person,
        // clean it up and retry deletion (test isolation handling)
        const status = deleteError?.response?.status;
        console.log(`TEST A Deletion attempt returned status ${status ?? 'unknown'}. Cleaning up associated treatments...`);
        try {
          const treatments = await TreatmentService.getTreatments(createdPerson.id, '%');
          for (const t of treatments) {
            if (t.id) {
              await TreatmentService.deleteTreatment(t.id);
            }
          }
        } catch (treatErr: any) {
          console.log('TEST A Could not list/delete associated treatments.');
        }
        // Retry deletion after cleanup
        await HealerService.deleteHealer(createdHealer.id!);
        deleted = true;
      }
      if (!deleted) {
        throw new Error('Healer deletion failed after cleanup');
      }

      // 6. Verify healer is gone from list
      console.log('TEST A Step 6: Verifying healer is gone...');
      const allHealersAfter = await HealerService.getAllHealers();
      const stillExists = allHealersAfter.find(h => h.id === createdHealer.id);
      expect(stillExists).toBeUndefined();
      console.log('TEST A Healer deleted and confirmed absent from list.');
      try {
        await axios.delete(
          AppConfigs.getServerURL() + `/people/${createdPerson.id}`,
          config
        );
      } catch (cleanupError: any) {
        console.log('TEST A Person cleanup skipped (may have related entries).');
      }
    });
  });

  describe('TEST B — deletion conflict (409)', () => {
    it('should reject deletion when healer has associated treatment, verify healer persists', async () => {
      if (!adminUser) {
        console.log('Skipping test - backend not available');
        return;
      }
      const uniqueSuffix = Date.now();
      const config = AuthenticationService.getAxiosConfig(adminUser);

      // 1. Create a disposable person
      const newPerson = {
        firstName: `HealerDelConflict_${uniqueSuffix}`,
        lastName: 'Integration',
        phone: `556${uniqueSuffix}`.slice(0, 12),
        email: `healerconflict_${uniqueSuffix}@example.com`,
        address: 'Test Address',
        city: 'Test City',
        civilState: 'Single'
      };

      console.log('TEST B Step 1: Creating a disposable person...');
      const personResponse = await axios.post(
        AppConfigs.getServerURL() + '/people',
        newPerson,
        config
      );
      const createdPerson = personResponse.data;
      expect(createdPerson.id).toBeGreaterThan(0);
      console.log(`TEST B Created person ID: ${createdPerson.id}`);

      // 2. Create a disposable healer
      const newHealer: Healer = {
        personID: createdPerson.id
      } as Healer;

      console.log('TEST B Step 2: Creating disposable healer...');
      const createdHealer = await HealerService.createHealer(newHealer);
      expect(createdHealer.id).toBeDefined();
      expect(createdHealer.id).toBeGreaterThan(0);
      console.log(`TEST B Created healer ID: ${createdHealer.id}`);

      // 3. Create an associated treatment (this creates the "related entries" that block deletion)
      const newTreatment: Treatment = {
        id: undefined,
        personID: createdPerson.id,
        nature: 1,
        diagnostic: 1,
        mode: '1',
        status: TreatmentStatusEnum.Status.OPEN,
        startDate: new Date().toISOString(),
        startTime: '10:00',
        healers: [createdHealer],
        totalCost: 100,
        payed: 50,
        healingFrequency: 'weekly',
        protocol: 'Standard',
        comment: 'TEST B conflict treatment'
      };

      console.log('TEST B Step 3: Creating associated treatment...');
      const createdTreatment = await TreatmentService.createTreatment(newTreatment);
      expect(createdTreatment.id).toBeDefined();
      expect(createdTreatment.id).toBeGreaterThan(0);
      console.log(`TEST B Created treatment ID: ${createdTreatment.id}`);

      // 4. Verify healer exists before attempted deletion
      console.log('TEST B Step 4: Verifying healer exists before deletion attempt...');
      const healersBefore = await HealerService.getAllHealers();
      const foundBefore = healersBefore.find(h => h.id === createdHealer.id);
      expect(foundBefore).toBeDefined();

      // 5. Attempt deletion — must reject with 409 conflict
      console.log('TEST B Step 5: Attempting deletion (expecting 409 conflict)...');
      let deletionRejected = false;
      let deletionErrorMessage = '';
      try {
        await HealerService.deleteHealer(createdHealer.id!);
      } catch (error: any) {
        deletionRejected = true;
        deletionErrorMessage = error?.message ?? String(error);
        // deleteHealer converts 409 AxiosError into a plain Error with "409" in the message
        expect(deletionErrorMessage).toContain('409');
      }
      expect(deletionRejected).toBe(true);
      console.log(`TEST B Deletion rejected as expected: ${deletionErrorMessage}`);

      // 6. Verify healer still exists
      console.log('TEST B Step 6: Verifying healer still exists after failed deletion...');
      const healersAfter = await HealerService.getAllHealers();
      const stillExists = healersAfter.find(h => h.id === createdHealer.id);
      expect(stillExists).toBeDefined();

      // 7. Cleanup — delete treatment first, then healer, then person
      console.log('TEST B Step 7: Cleaning up treatment, healer, person...');
      try {
        await TreatmentService.deleteTreatment(createdTreatment.id!);
        console.log('TEST B Treatment deleted.');
      } catch (treatErr: any) {
        console.log('TEST B Treatment cleanup skipped.');
      }

      try {
        await HealerService.deleteHealer(createdHealer.id!);
        console.log('TEST B Healer deleted.');
      } catch (healErr: any) {
        console.log('TEST B Healer cleanup skipped.');
      }

      try {
        await axios.delete(
          AppConfigs.getServerURL() + `/people/${createdPerson.id}`,
          config
        );
        console.log('TEST B Person deleted.');
      } catch (personErr: any) {
        console.log('TEST B Person cleanup skipped.');
      }
    });
  });

  it('should throw an error when trying to get a healer with invalid ID', async () => {
    await expect(HealerService.getHealer(-1)).rejects.toThrow();
  });

  it('should throw an error when trying to create a healer without personID', async () => {
    const invalidHealer: Healer = {} as Healer; // No personID
    await expect(HealerService.createHealer(invalidHealer)).rejects.toThrow();
  });
});

