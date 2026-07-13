import { Listing, ListingApiResponse } from "../types/listing";
import { ListingMutationInput } from "../types/listingForm";

const ASSET_BASE_URL = "http://localhost:8000";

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

export const getName = (value: unknown): string => {
  if (typeof value === "string") return value;
  if (value && typeof value === "object" && "name" in value) {
    return String((value as { name?: unknown }).name ?? "");
  }
  return "";
};

export const getCookieValue = (name: string): string => {
  const needle = `${name}=`;
  return (
    document.cookie
      .split(";")
      .map((part) => part.trim())
      .find((part) => part.startsWith(needle))
      ?.slice(needle.length) ?? ""
  );
};

export const normalizeListing = (item: ListingApiResponse): Listing => ({
  id: item.id,
  categoryId: Number(item.categoryId ?? item.category_id ?? 0),
  category: getName(item.category),
  materialId: Number(item.materialId ?? item.material_id ?? 0),
  material: getName(item.material),
  title: item.title,
  price: Number(item.price),
  condition: item.condition,
  description: item.description ?? "",
  location: item.location,
  listedDate: item.listedDate,
  images: getImageUrls(item),
  sellerId: item.seller,
  seller: {
    ...item.seller_details,
    avatar: "/images/avatar.png",
    rating: 4.8,
    reviewsCount: 42,
    followers: 120,
    since: "2024",
    location: item.location,
  },
  deletedAt: item.deleted_at ?? null,
});

export const extractErrorMessage = async (
  response: Response,
): Promise<string> => {
  const contentType = response.headers.get("content-type") ?? "";
  if (contentType.includes("text/html")) {
    return `Received HTML instead of JSON from ${response.url || "the listings API"}`;
  }

  try {
    const data = await response.json();
    if (typeof data?.message === "string" && data.message.length > 0)
      return data.message;
    if (typeof data?.detail === "string" && data.detail.length > 0)
      return data.detail;
    if (typeof data?.error === "string" && data.error.length > 0)
      return data.error;
  } catch {
    // Ignore JSON parsing errors and fall back to the status text.
  }

  return `${response.status} ${response.statusText}`.trim();
};

export type RequestJsonOptions = RequestInit & {
  includeCsrf?: boolean;
};

export const requestJson = async <T>(
  input: RequestInfo | URL,
  options: RequestJsonOptions = {},
): Promise<T> => {
  const { includeCsrf = false, headers, ...init } = options;
  const requestHeaders = new Headers(headers);

  if (includeCsrf) {
    const csrfToken = getCookieValue("csrf");
    if (csrfToken) {
      requestHeaders.set("X-CSRF-Token", csrfToken);
    }
  }

  const response = await fetch(input, {
    credentials: "include",
    headers: requestHeaders,
    ...init,
  });

  const contentType = response.headers.get("content-type") ?? "";

  if (!response.ok) {
    throw new Error(await extractErrorMessage(response));
  }

  if (contentType.includes("text/html")) {
    throw new Error(
      `Received HTML instead of JSON from ${response.url || "the listings API"}`,
    );
  }

  return (await response.json()) as T;
};

export const buildListingFormData = (input: ListingMutationInput): FormData => {
  const formData = new FormData();
  const existingImageUrls = input.images
    .filter((image) => !image.file)
    .map((image) => getStoredAssetUrl(image.url))
    .filter(Boolean);

  formData.append(
    "listing_data",
    JSON.stringify({
      title: input.title,
      category_id: input.categoryId,
      material_id: input.materialId,
      price: input.price,
      condition: input.condition,
      description: input.description,
      location: input.location,
      image_urls: existingImageUrls,
    }),
  );

  input.images
    .filter((image) => image.file)
    .forEach((image, index) => {
      formData.append(
        "images",
        image.file as File,
        image.name ?? `upload-${index}`,
      );
    });

  return formData;
};

export const fetchMutation = async <T>(
  url: string,
  method: "POST" | "PUT" | "DELETE",
  body?: FormData,
): Promise<T> =>
  requestJson<T>(url, {
    method,
    body,
    includeCsrf: true,
  });
