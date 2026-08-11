import api from "@/lib/api/client";
import type { SearchResult, SearchResultType } from "@/types/search.type";

export interface GlobalSearchParams {
  q: string;
  type?: SearchResultType | "all";
  workspaceId?: string;
}

export async function globalSearchService(
  params: GlobalSearchParams,
  signal?: AbortSignal,
): Promise<SearchResult[]> {
  try {
    const qs = new URLSearchParams({
      q: params.q,
      type: params.type ?? "all",
    });

    if (params.workspaceId) qs.set("workspaceId", params.workspaceId);
    const relativePath = `/api/search?${qs.toString()}`;
    const url = `${relativePath}`;
    const { data } = await api.get(url, {
      signal, //AbortController signal - axios cancels the request if signal fires
    });

    if (!data.success) throw new Error(data.message);
    return data.data as SearchResult[];
  } catch (error) {
    console.error("[globalSearchService] Failed: ", error);
    throw new Error();
  }
}
