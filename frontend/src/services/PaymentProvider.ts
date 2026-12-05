export type PaymentMode = 'REAL' | 'DEMONSTRATION';

export interface PaymentIntent {
  id: string;
  clientSecret?: string;
  amount: number;
  currency: string;
  status: 'pending' | 'succeeded' | 'failed' | 'canceled';
  metadata?: Record<string, string>;
}

export interface PaymentResult {
  success: boolean;
  paymentIntentId?: string;
  error?: string;
  demonstration?: boolean;
}

export interface PaymentProviderConfig {
  mode: PaymentMode;
  stripePublishableKey?: string;
  demonstrationDelayMs?: number;
  demonstrationSuccessRate?: number;
}

const DEFAULT_CONFIG: PaymentProviderConfig = {
  mode: (import.meta.env.VITE_PAYMENT_MODE as PaymentMode) || 'DEMONSTRATION',
  stripePublishableKey: import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY,
  demonstrationDelayMs: 1500,
  demonstrationSuccessRate: 1.0,
};

class PaymentProvider {
  private config: PaymentProviderConfig;
  private demonstrationCallCount = 0;

  constructor(config: Partial<PaymentProviderConfig> = {}) {
    this.config = { ...DEFAULT_CONFIG, ...config };
  }

  setMode(mode: PaymentMode): void {
    this.config.mode = mode;
  }

  getMode(): PaymentMode {
    return this.config.mode;
  }

  isDemonstrationMode(): boolean {
    return this.config.mode === 'DEMONSTRATION';
  }

  async createPaymentIntent(
    amount: number,
    currency: string = 'USD',
    metadata?: Record<string, string>
  ): Promise<PaymentIntent> {
    if (this.isDemonstrationMode()) {
      return this.createDemonstrationIntent(amount, currency, metadata);
    }
    return this.createRealIntent(amount, currency, metadata);
  }

  async confirmPayment(
    paymentIntentId: string,
    paymentMethodId?: string
  ): Promise<PaymentResult> {
    if (this.isDemonstrationMode()) {
      return this.confirmDemonstrationPayment(paymentIntentId);
    }
    return this.confirmRealPayment(paymentIntentId, paymentMethodId);
  }

  private async createDemonstrationIntent(
    amount: number,
    currency: string,
    metadata?: Record<string, string>
  ): Promise<PaymentIntent> {
    const intent: PaymentIntent = {
      id: `demo_${Date.now()}_${++this.demonstrationCallCount}`,
      amount,
      currency,
      status: 'pending',
      metadata: {
        ...metadata,
        mode: 'demonstration',
      },
    };
    return intent;
  }

  private async createRealIntent(
    amount: number,
    currency: string,
    metadata?: Record<string, string>
  ): Promise<PaymentIntent> {
    const response = await fetch(`${import.meta.env.VITE_API_URL || ''}/api/payments/create-intent`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ amount, currency, metadata }),
    });
    if (!response.ok) {
      throw new Error('Failed to create payment intent');
    }
    return response.json();
  }

  private async confirmDemonstrationPayment(paymentIntentId: string): Promise<PaymentResult> {
    await new Promise((resolve) => setTimeout(resolve, this.config.demonstrationDelayMs));
    const success = Math.random() < (this.config.demonstrationSuccessRate ?? 1.0);
    return {
      success,
      paymentIntentId,
      demonstration: true,
      error: success ? undefined : 'Demonstration payment declined (simulated)',
    };
  }

  private async confirmRealPayment(
    paymentIntentId: string,
    paymentMethodId?: string
  ): Promise<PaymentResult> {
    const response = await fetch(`${import.meta.env.VITE_API_URL || ''}/api/payments/confirm`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ paymentIntentId, paymentMethodId }),
    });
    const data = await response.json();
    return {
      success: response.ok,
      paymentIntentId,
      error: data.error,
      demonstration: false,
    };
  }

  getStripePublishableKey(): string | undefined {
    return this.config.stripePublishableKey;
  }
}

export const paymentProvider = new PaymentProvider();

export function configurePaymentProvider(config: Partial<PaymentProviderConfig>): void {
  Object.assign(paymentProvider, new PaymentProvider(config));
}