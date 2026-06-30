import { Seller } from "../types/listing";

const API_BASE_URL = "/api/v1/listings";
const ASSET_BASE_URL = "http://localhost:8000";
const DEFAULT_AVATAR = "/images/avatar.png";

export const normalizeAssetUrl = (url: string): string => {
  if (!url) return "";
  if (/^(?:https?:|data:|blob:)/.test(url)) return url;
  return new URL(url, ASSET_BASE_URL).toString();
};

export const getStoredAssetUrl = (url: string): string => {
  if (!url || /^(?:data:|blob:)/.test(url)) return url;
  if (!/^https?:/.test(url)) return url;

  try {
    const parsedUrl = new URL(url);
    const assetBaseUrl = new URL(ASSET_BASE_URL);

    if (parsedUrl.origin !== assetBaseUrl.origin) {
      return url;
    }

    return `${parsedUrl.pathname}${parsedUrl.search}${parsedUrl.hash}`;
  } catch {
    return url;
  }
};

export const normalizeSeller = (seller: unknown): Seller => {
  if (seller && typeof seller === "object") {
    const value = seller as Partial<Seller>;
    return {
      name: value.name ?? "Seller",
      avatar: value.avatar ?? DEFAULT_AVATAR,
      rating: value.rating ?? 0,
      reviewsCount: value.reviewsCount ?? 0,
    };
  }

  const sellerId = typeof seller === "string" ? seller : "";
  return {
    name: sellerId ? `Seller ${sellerId.slice(0, 8)}` : "Seller",
    avatar: DEFAULT_AVATAR,
    rating: 0,
    reviewsCount: 0,
  };
};

export const getImageUrls = (item: { images?: unknown }): string[] => {
  if (!Array.isArray(item.images)) return [];

  return item.images
    .map((image) => {
      if (typeof image === "string") return image;
      if (image && typeof image === "object" && "url" in image) {
        return String((image as { url?: unknown }).url ?? "");
      }
      return "";
    })
    .map(normalizeAssetUrl)
    .filter(Boolean);
};