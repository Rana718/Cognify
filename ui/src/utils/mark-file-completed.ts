import api from "@/lib/api/client";

export async function markFileCompleted(
  userId: string,
  fileId: string,
  folderId: string,
  workspaceId: string,
  minutesSpent?: number,
  completedViaFlashcards = false,
): Promise<void> {
  try {
    await api.post("/api/user/progress", {
      userId,
      fileId,
      folderId,
      workspaceId,
      minutesSpent,
      completedViaFlashcards,
    });
  } catch (error) {
    console.error("[markFileCompleted] failed: ", error);
  }
}
