export type WorkspaceMemberRole = "editor" | "viewer";

export interface WorkspaceMemberDB {
  userId: string;
  role: WorkspaceMemberRole;
  addedAt?: string | Date;
}

export interface ConceptGraphNode {
  id: string;
  label: string;
  fileCount: number;
}

export interface ConceptGraphEdge {
  source: string;
  target: string;
}

export interface ConceptGraphData {
  nodes: ConceptGraphNode[];
  edges: ConceptGraphEdge[];
  generatedAt: string | Date;
}

export interface FlashcardUsage {
  setsGenerated: number;
  resetAt: string | Date;
}

export interface WorkSpace {
  _id: string;
  workspace_owner: string;
  title?: string;
  iconId?: string;
  data?: string;
  inTrash?: string;
  logo?: string;
  bannerUrl?: string;
  folders?: string[];
  members?: WorkspaceMemberDB[];
  isPublic?: boolean;
  termIndex?: Record<string, string[]>;
  termIndexStale?: boolean;
  termIndexLastBuilt?: string | Date;
  conceptGraph?: ConceptGraphData | null;
  conceptGraphStale?: boolean;
  conceptGraphStatus?: "idle" | "generating" | "completed" | "error";
  flashcardUsage?: FlashcardUsage;
  createdAt?: string | Date;
  updatedAt?: string | Date;
}
