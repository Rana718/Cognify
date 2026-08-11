export interface FlashcardSet {
  _id: string;
  title: string;
  description?: string;
  workspaceId: string;
  folderId?: string | null;
  resourceId: string;
  resourceType: "Workspace" | "Folder" | "File";
  createdBy: string;
  totalCards: number;
  flashcards: string[];
  sourceSnapshot?: {
    fileIds: string[];
    blockCount: number;
    totalChars: number;
  };
  desiredTypes?: string[];
  isOutdated?: boolean;
  dueCount?: number;
  createdAt?: string | Date;
  updatedAt?: string | Date;
}
