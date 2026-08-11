export type NotificationType =
  | "invitation_received"
  | "invitation_rejected"
  | "invitation_accepted";

export interface Notification {
  _id: string;
  recipientId: string;
  senderId: string;
  senderUsername: string;
  type: NotificationType;
  workspaceId: string;
  workspaceTitle: string;
  invitationId?: string;
  role?: "editor" | "viewer";
  read: boolean;
  createdAt: string | Date;
  updatedAt: string | Date;
}
