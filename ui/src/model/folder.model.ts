import type { ConceptGraphData } from "./workspace.model";

export interface Folder {
  _id?: string;
  createdAt: string | Date;
  title: string;
  iconId?: string;
  data?: string;
  inTrash?: string;
  bannerUrl?: string;
  workspaceId?: string;
  files?: string[];
  isPDFWorkspace?: boolean;
  status?: "idle" | "processing" | "completed" | "error";
  progress?: number;
  pdfUrl?: string;
  pageCount?: number;
  pdfFingerprint?: string;
  startOffset?: number;
  endOffset?: number;
  totalFileCount?: number;
  pdfType?: "book" | "research" | "slides" | "notes";
  currentFileCount?: number;
  conceptGraph?: ConceptGraphData | null;
  conceptGraphStale?: boolean;
  conceptGraphStatus?: "idle" | "processing" | "completed" | "error";
  updatedAt?: string | Date;
}
