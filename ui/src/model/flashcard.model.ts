export type FlashcardTypes =
  | "question-answer"
  | "fill-in-the-blank"
  | "mcq"
  | "diagram"
  | "chart"
  | "image-labeling";

export interface ChartData {
  chartType: "bar" | "line" | "pie";
  labels: string[];
  values: number[];
  title?: string;
}

export interface FlashcardSource {
  fileIds: string[];
  blockIds: string[];
  startBlockId?: string;
  endBlockId?: string;
  blocksState: Record<
    string,
    { updatedAt: string | Date; contentHash?: string }
  >;
}

export interface Flashcard {
  _id: string;
  question: string;
  answer: string;
  type: FlashcardTypes;
  options?: string[];
  diagram?: string;
  chartData?: ChartData | null;
  source_context?: string;
  parentSetId?: string;
  resourceId: string;
  resourceType: "Workspace" | "Folder" | "File";
  createdBy: string;
  createdFor?: string;
  source: FlashcardSource;
  isOutdated?: boolean;
  progress?: {
    interval: number;
    difficulty: number;
    repetition: number;
    dueDate: string;
    lastReviewed: string | null;
  } | null;
  createdAt?: string | Date;
  updatedAt?: string | Date;
}
