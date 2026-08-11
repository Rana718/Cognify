"use client";

import type React from "react";
import { UserProvider } from "@/lib/providers/user-provider";

export default function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <UserProvider>{children}</UserProvider>;
}
