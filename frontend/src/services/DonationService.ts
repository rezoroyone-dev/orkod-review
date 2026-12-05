import AppConfigs from "@/AppConfigs";
import apiClient from "@/plugins/axios";
import axios from "axios";
import { paymentProvider, PaymentResult } from "@/services/PaymentProvider";

export interface Donation {
  id?: number;
  name: string;
  amount: number;
  message: string;
  isApproved?: boolean;
  isPublic?: boolean;
  createdAt?: string;
}

export interface DonationFeed {
  enabled: boolean;
  donations: Donation[];
}

export interface CreateDonationResult {
  donation: Donation;
  payment: PaymentResult;
}

export default class DonationService {
  public static async getPublicDonations(): Promise<DonationFeed> {
    const response = await axios.get(
      AppConfigs.getServerURL() + "/public/donations"
    );
    return response.data;
  }

  public static async createDonation(
    name: string,
    amount: number,
    message: string,
    isPublic = false
  ): Promise<Donation> {
    const response = await axios.post(
      AppConfigs.getServerURL() + "/public/donations",
      { name, amount, message, isPublic }
    );
    return response.data;
  }

  public static async createDonationWithPayment(
    name: string,
    amount: number,
    message: string,
    isPublic = false
  ): Promise<CreateDonationResult> {
    const paymentIntent = await paymentProvider.createPaymentIntent(
      Math.round(amount * 100),
      'USD',
      { type: 'donation', name, message, isPublic: String(isPublic) }
    );

    const paymentResult = await paymentProvider.confirmPayment(paymentIntent.id);

    let donation: Donation;
    if (paymentResult.success) {
      const response = await axios.post(
        AppConfigs.getServerURL() + "/public/donations",
        { name, amount, message, isPublic, paymentIntentId: paymentIntent.id }
      );
      donation = response.data;
    } else {
      donation = {
        id: -1,
        name,
        amount,
        message,
        isPublic,
        isApproved: false,
        createdAt: new Date().toISOString(),
      };
    }

    return { donation, payment: paymentResult };
  }

  public static async adminListDonations(): Promise<DonationFeed> {
    const response = await apiClient.get(
      AppConfigs.getServerURL() + "/donations"
    );
    return response.data;
  }

  public static async adminApproveDonation(id: number): Promise<void> {
    await apiClient.post(
      AppConfigs.getServerURL() + `/donations/${id}/approve`
    );
  }

  public static async adminDeleteDonation(id: number): Promise<void> {
    await apiClient.delete(
      AppConfigs.getServerURL() + `/donations/${id}`
    );
  }

  public static async setDonationsVisible(visible: boolean): Promise<void> {
    await apiClient.post(
      AppConfigs.getServerURL() + "/settings/donationsVisible",
      { visible }
    );
  }
}