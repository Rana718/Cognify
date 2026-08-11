export type SearchResultType = "workspace" | "folder" | "file";

export interface SearchResult {
  _id: string;
  type: SearchResultType;
  title: string;
  iconId?: string;
  workspaceId: string;
  workspaceTitle: string;
  folderId?: string;
  folderTitle?: string;
  matchedInContent?: boolean;
  snippet?: string;
  updatedAt: string;
}
