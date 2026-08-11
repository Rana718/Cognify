export interface IBlock {
  id: string;
  type: string;
  props: any;
  content: any;
  plainText: string;
  structuredText: any;
  contentHash?: string;
  updatedAt: string | Date;
}

export interface BlockMapEntry {
  id: string;
  start: number;
  end: number;
  type?: string;
}

export interface AutoSummarySection {
  heading: string;
  summary: string;
  blockId: string;
}

export interface AutoSummary {
  sections: AutoSummarySection[];
  totalWords: number;
  generatedAt: string | Date;
}

export interface File {
  _id?: string;
  title: string;
  iconId?: string;
  workspaceId?: string;
  folderId?: string;
  bannerUrl?: string;
  inTrash?: string | null;
  createdAt: string | Date;
  lastUpdated: string | Date;
  contentBinary: { data: number[] } | Uint8Array | null;
  blocks: Record<string, IBlock> | Map<string, IBlock>;
  blockOrder: string[];
  contentLastModified: string | Date;
  deletedAt?: string | Date | null;
  blockMap?: BlockMapEntry[];
  contentHash?: string;
  prerequisites?: string[];
  readingTimeMinutes?: number;
  plainText?: string;
  structuredText?: string;
  autoSummary?: AutoSummary | null;
  simplifiedContent?: string;
  simplificationOutdated?: boolean;
  simplifiedAt?: string | Date;
  source?: string;
  pageNumber?: number;
  terms?: string[];
  version?: number;
  updatedAt?: string | Date;
}
