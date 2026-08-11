export type AvatarType = "image" | "initial";

export interface LastStudied {
  setId: string;
  setTitle: string;
  cardIndex: number;
  totalCards: number;
  resourceType: "Workspace" | "Folder" | "File";
  workspaceId: string;
  folderId?: string | null;
  studiedAt: string | Date;
}

export interface User {
  _id?: string;
  username: string;
  email: string;
  isVerified: boolean;
  workspace?: string[];
  avatarType: AvatarType;
  avatarUrl?: string | null;
  avatarInitials: string;
  lastStudied?: LastStudied | null;
  createdAt?: string | Date;
  updatedAt?: string | Date;
}

export interface PublicUser {
  _id: string;
  username: string;
  email: string;
  avatarType: AvatarType;
  avatarUrl?: string | null;
  avatarInitials: string;
}
