import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { paymentProvider, configurePaymentProvider } from '@/services/PaymentProvider';

const DEMONSTRATION_MESSAGE = 'DEMONSTRATION ONLY — NO PAYMENT WAS PROCESSED. NO MONEY WAS CHARGED.';

describe('PaymentProvider - Demo Mode Bypass Protection', () => {
  beforeEach(() => {
    vi.resetModules();
    (import.meta.env as unknown as { PROD: boolean }).PROD = false;
    configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
  });

  afterEach(() => {
    (import.meta.env as unknown as { PROD: boolean }).PROD = false;
    configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 1500 });
  });

  describe('Production Environment Guard', () => {
    it('prevents enabling DEMONSTRATION mode in production via setMode', () => {
      (import.meta.env as unknown as { PROD: boolean }).PROD = true;
      
      configurePaymentProvider({ mode: 'REAL', demonstrationDelayMs: 0 });
      paymentProvider.setMode('DEMONSTRATION');
      
      // Mode should remain REAL, not change to DEMONSTRATION
      expect(paymentProvider.getMode()).toBe('REAL');
      
      (import.meta.env as unknown as { PROD: boolean }).PROD = false;
    });

    it('allows DEMONSTRATION mode in development', () => {
      (import.meta.env as unknown as { PROD: boolean }).PROD = false;
      
      configurePaymentProvider({ mode: 'REAL', demonstrationDelayMs: 0 });
      paymentProvider.setMode('DEMONSTRATION');
      expect(paymentProvider.getMode()).toBe('DEMONSTRATION');
    });

    it('allows REAL mode in production', () => {
      (import.meta.env as unknown as { PROD: boolean }).PROD = true;
      
      configurePaymentProvider({ mode: 'DEMONSTRATION', stripePublishableKey: 'pk_test_123', demonstrationDelayMs: 0 });
      paymentProvider.setMode('REAL');
      expect(paymentProvider.getMode()).toBe('REAL');
      
      (import.meta.env as unknown as { PROD: boolean }).PROD = false;
    });
  });

  describe('Demo Mode Payment Results', () => {
    it('returns demonstration message in PaymentResult when in demo mode', async () => {
      configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
      const result = await paymentProvider.confirmPayment('demo_test_123');
      
      expect(result.success).toBe(true);
      expect(result.demonstration).toBe(true);
      expect(result.demonstrationMessage).toBe(DEMONSTRATION_MESSAGE);
    });

    it('includes demonstration: true and demonstrationMessage in result', async () => {
      configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
      const intent = await paymentProvider.createPaymentIntent(1000, 'EUR', { test: 'data' });
      const result = await paymentProvider.confirmPayment(intent.id);
      
      expect(result.demonstration).toBe(true);
      expect(result.demonstrationMessage).toBe(DEMONSTRATION_MESSAGE);
    });
  });

  describe('Real Mode Behavior', () => {
    it('getMode returns REAL when configured', () => {
      configurePaymentProvider({ 
        mode: 'REAL', 
        stripePublishableKey: 'pk_test_123',
        demonstrationDelayMs: 0 
      });
      
      expect(paymentProvider.getMode()).toBe('REAL');
    });

    it('isDemonstrationMode returns false in REAL mode', () => {
      configurePaymentProvider({ mode: 'REAL', demonstrationDelayMs: 0 });
      expect(paymentProvider.isDemonstrationMode()).toBe(false);
    });
  });

  describe('isDemonstrationMode', () => {
    it('returns false in production even if mode is DEMONSTRATION', () => {
      (import.meta.env as unknown as { PROD: boolean }).PROD = true;
      
      configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
      expect(paymentProvider.isDemonstrationMode()).toBe(false);
      
      (import.meta.env as unknown as { PROD: boolean }).PROD = false;
    });

    it('returns true in development when mode is DEMONSTRATION', () => {
      (import.meta.env as unknown as { PROD: boolean }).PROD = false;
      
      configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
      expect(paymentProvider.isDemonstrationMode()).toBe(true);
    });

    it('returns false when mode is REAL', () => {
      configurePaymentProvider({ mode: 'REAL', demonstrationDelayMs: 0 });
      expect(paymentProvider.isDemonstrationMode()).toBe(false);
    });
  });

  describe('DEMONSTRATION_MESSAGE constant', () => {
    it('contains expected text', () => {
      expect(DEMONSTRATION_MESSAGE).toBe('DEMONSTRATION ONLY — NO PAYMENT WAS PROCESSED. NO MONEY WAS CHARGED.');
      expect(DEMONSTRATION_MESSAGE).toContain('NO PAYMENT');
      expect(DEMONSTRATION_MESSAGE).toContain('NO MONEY');
    });
  });

  describe('configurePaymentProvider', () => {
    it('can reconfigure the singleton provider', async () => {
      configurePaymentProvider({ mode: 'DEMONSTRATION', demonstrationDelayMs: 0 });
      const result = await paymentProvider.confirmPayment('test_123');
      
      expect(result.demonstration).toBe(true);
      expect(result.demonstrationMessage).toBe(DEMONSTRATION_MESSAGE);
    });
  });
});