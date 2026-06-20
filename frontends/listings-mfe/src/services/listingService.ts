import type {
  Listing,
  ListingApiResponse,
  ListingPreviewApiResponse,
  ListingPreview,
  Seller,
  TaxonomyOption,
} from "../types/listing";
import type {
  ListingImageValue,
  ListingMutationInput,
} from "../types/listingForm";

const API_BASE_URL = "/api/v1/listings";
const ASSET_BASE_URL = "http://localhost:8000";
const DEFAULT_AVATAR = "/images/avatar.png";

const getName = (value: unknown): string => {
  if (typeof value === "string") return value;
  if (value && typeof value === "object" && "name" in value) {
    return String((value as { name?: unknown }).name ?? "");
  }
  return "";
};

const getCookieValue = (name: string): string => {
  const needle = `${name}=`;
  return (
    document.cookie
      .split(";")
      .map((part) => part.trim())
      .find((part) => part.startsWith(needle))
      ?.slice(needle.length) ?? ""
  );
};

const normalizeAssetUrl = (url: string): string => {
  if (!url) return "";
  if (/^(?:https?:|data:|blob:)/.test(url)) return url;
  return new URL(url, ASSET_BASE_URL).toString();
};

const getStoredAssetUrl = (url: string): string => {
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

const normalizeSeller = (seller: unknown): Seller => {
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

const getImageUrls = (item: { images?: unknown }): string[] => {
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

const normalizeListing = (item: ListingApiResponse): Listing => ({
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
  seller: normalizeSeller(item.seller),
});

const extractErrorMessage = async (response: Response): Promise<string> => {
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

type RequestJsonOptions = RequestInit & {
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

const buildListingFormData = (input: ListingMutationInput): FormData => {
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

const fetchMutation = async <T>(
  url: string,
  method: "POST" | "PUT" | "DELETE",
  body?: FormData,
): Promise<T> =>
  requestJson<T>(url, {
    method,
    body,
    includeCsrf: true,
  });

export const listingService = {
  async getListings(): Promise<ListingPreview[]> {
    const data = await requestJson<ListingPreviewApiResponse[]>(
      `${API_BASE_URL}?skip=0&limit=100`,
    );

    return data.map((item) => ({
      id: item.id,
      title: item.title,
      category: getName(item.category),
      material: getName(item.material),
      price: Number(item.price),
      image: normalizeAssetUrl(
        typeof item.image === "string" ? item.image : "",
      ),
      badge: item.badge,
      badgePosition: item.badgePosition,
    }));
  },

  async getListingById(id: string): Promise<Listing> {
    const data = await requestJson<ListingApiResponse>(`${API_BASE_URL}/${id}`);
    return normalizeListing(data);
  },

  async getCategories(): Promise<TaxonomyOption[]> {
    return requestJson<TaxonomyOption[]>(`${API_BASE_URL}/categories`);
  },

  async getMaterials(): Promise<TaxonomyOption[]> {
    return requestJson<TaxonomyOption[]>(`${API_BASE_URL}/materials`);
  },

  async createListing(input: ListingMutationInput): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/`,
      "POST",
      buildListingFormData(input),
    );
    return normalizeListing(data);
  },

  async updateListing(
    id: string,
    input: ListingMutationInput,
  ): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/${id}`,
      "PUT",
      buildListingFormData(input),
    );
    return normalizeListing(data);
  },

  async getMyListings(): Promise<
    (Listing & { status: "available" | "sold" })[]
  > {
    const data = await requestJson<ListingApiResponse[]>(
      `${API_BASE_URL}/me?skip=0&limit=100`,
    );
    return data.map((item) => ({
      ...normalizeListing(item),
      status: item.deleted_at ? "sold" : "available",
    }));
  },

  async deleteListing(id: string): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/${id}`,
      "DELETE",
    );
    return normalizeListing(data);
  },
};
