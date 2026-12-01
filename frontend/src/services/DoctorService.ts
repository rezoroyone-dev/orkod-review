import AppConfigs from "@/AppConfigs";
import axios from "axios";

export interface Doctor {
  id: number;
  title?: string;
  firstName?: string;
  lastName?: string;
  specialty?: string;
  city?: string;
  about?: string;
  certifications?: string;
  yearsExperience?: number;
  workingHours?: string;
  photoUrl?: string;
  verified?: boolean;
  isAcceptingNew?: boolean;
  ratingAvg?: number;
  ratingCount?: number;
}

export interface Review {
  id: number;
  targetType: "doctor" | "healer";
  targetId: number;
  targetName?: string;
  rating: number;
  title?: string;
  comment?: string;
  authorName?: string;
  createdAt?: string;
}

export interface ReviewInput {
  targetType: "doctor" | "healer";
  targetId: number;
  rating: number;
  title?: string;
  comment?: string;
  authorName: string;
  authorEmail?: string;
}

const SENSITIVE_KEYS = ['phone', 'email', 'address', 'birthDate', 'folderNumber', 'personID', 'licenseNumber'];

interface RawDoctor {
  id?: unknown;
  title?: unknown;
  firstName?: unknown;
  lastName?: unknown;
  specialty?: unknown;
  city?: unknown;
  about?: unknown;
  certifications?: unknown;
  yearsExperience?: unknown;
  workingHours?: unknown;
  photoUrl?: unknown;
  verified?: unknown;
  isAcceptingNew?: unknown;
  ratingAvg?: unknown;
  ratingCount?: unknown;
}

interface RawReview {
  id?: unknown;
  targetType?: unknown;
  targetId?: unknown;
  targetName?: unknown;
  rating?: unknown;
  title?: unknown;
  comment?: unknown;
  authorName?: unknown;
  authorEmail?: unknown;
  createdAt?: unknown;
}

function sanitizeDoctor(raw: unknown): Doctor {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) {
    return { id: 0 };
  }
  const r = raw as RawDoctor;
  const doctor: Doctor = {
    id: Number(r.id as number),
    title: r.title as string | undefined,
    firstName: r.firstName as string | undefined,
    lastName: r.lastName as string | undefined,
    specialty: r.specialty as string | undefined,
    city: r.city as string | undefined,
    about: r.about as string | undefined,
    certifications: r.certifications as string | undefined,
    yearsExperience: Number(r.yearsExperience as number) || undefined,
    workingHours: r.workingHours as string | undefined,
    photoUrl: r.photoUrl as string | undefined,
    verified: r.verified as boolean | undefined,
    isAcceptingNew: r.isAcceptingNew as boolean | undefined,
  };
  if (typeof r.ratingAvg === "number" && Number.isFinite(r.ratingAvg)) {
    doctor.ratingAvg = r.ratingAvg as number;
  }
  if (typeof r.ratingCount === "number" && Number.isFinite(r.ratingCount)) {
    doctor.ratingCount = r.ratingCount as number;
  }
  // Defense in depth: never let private fields through even if a future
  // backend version accidentally includes them.
  for (const key of SENSITIVE_KEYS) {
    delete (doctor as unknown as Record<string, unknown>)[key];
  }
  return doctor;
}

function sanitizeReview(raw: unknown): Review | null {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return null;
  const r = raw as RawReview;
  const rating = Number(r.rating as number);
  if (!Number.isInteger(rating) || rating < 1 || rating > 5) return null;
  const review: Review = {
    id: Number(r.id as number),
    targetType: r.targetType === "healer" ? "healer" : "doctor",
    targetId: Number(r.targetId as number),
    targetName: r.targetName as string | undefined,
    rating,
    title: r.title as string | undefined,
    comment: r.comment as string | undefined,
    authorName: r.authorName as string | undefined,
    createdAt: r.createdAt as string | undefined,
  };
  delete (review as unknown as Record<string, unknown>).authorEmail;
  return review;
}

/**
 * Doctors directory + reviews client.
 *
 * Consumes the safe public backend endpoints (`GET/POST /api/public/doctors`,
 * `/api/public/reviews`). A 404 from either endpoint is treated as "directory
 * empty yet", which drives the honest empty state on the pages.
 */
export default class DoctorService {
  public static async getDoctors(): Promise<Doctor[]> {
    try {
      const response = await axios.get(AppConfigs.getServerURL() + "/public/doctors");
      const data: unknown[] = Array.isArray(response.data) ? response.data : [];
      return data.map(sanitizeDoctor).filter((d) => Number.isFinite(d.id));
    } catch (e: unknown) {
      if (isAxiosError404(e)) return [];
      throw e;
    }
  }

  public static async getDoctor(id: number): Promise<Doctor | null> {
    try {
      const response = await axios.get(AppConfigs.getServerURL() + `/public/doctors/${id}`);
      return sanitizeDoctor(response.data);
    } catch (e: unknown) {
      if (isAxiosError404(e)) return null;
      throw e;
    }
  }

  public static async getReviews(targetType: "doctor" | "healer", targetId: number): Promise<Review[]> {
    try {
      const response = await axios.get(AppConfigs.getServerURL() + "/public/reviews", {
        params: { targetType, targetId },
      });
      const data: unknown[] = Array.isArray(response.data) ? response.data : [];
      return data
        .map(sanitizeReview)
        .filter((r): r is Review => r !== null);
    } catch (e: unknown) {
      if (isAxiosError404(e)) return [];
      throw e;
    }
  }

  public static async submitReview(input: ReviewInput): Promise<Review> {
    const response = await axios.post(AppConfigs.getServerURL() + "/public/reviews", input);
    const review = sanitizeReview(response.data);
    if (!review) throw new Error("Invalid review response");
    return review;
  }
}

// Kept for reference/documentation of what is stripped by the sanitizer.
void SENSITIVE_KEYS;

function isAxiosError404(e: unknown): boolean {
  if (typeof e !== "object" || e === null) return false;
  const response = (e as Record<string, unknown>).response;
  if (typeof response !== "object" || response === null) return false;
  return (response as Record<string, unknown>).status === 404;
}