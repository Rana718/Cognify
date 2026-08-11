import api from "@/lib/api/client";

export interface FeedbackEntry {
  type: "Bug Report" | "Feature Request" | "Complement";
  message: string;
}

export interface SendFeedbackPayload {
  userEmail: string;
  feedbacks: FeedbackEntry[];
}

export async function sendFeedbackService(
  payload: SendFeedbackPayload,
): Promise<void> {
  const { userEmail, feedbacks } = payload;
  const relativePath = `/api/send-feedback`;
  const url = `${relativePath}`;
  const { data } = await api.post(url, { userEmail, feedbacks });
  if (!data.success) throw new Error(data.message);
  return data.data;
}
