/**
 * @component LogoutButton
 * @description A specialized trigger component that handles the application's 
 * teardown sequence during user sign-out. 
 * * * Key Responsibilities:
 * - Resource Cleanup: Explicitly disconnects WebSockets to prevent memory leaks or ghost connections.

 * - UX Consistency: Uses a 'ghost' variant to blend into navigation menus while maintaining accessibility.
 */
"use client";

import clsx from "clsx";
import { useRouter } from "next/navigation";
import type React from "react";
import { useAuth } from "@/lib/auth/auth-provider";
import { disconnectSocket } from "@/lib/socket/socket";
import { Button } from "../ui/button";

interface LogoutButtonProps {
  children: React.ReactNode;
  className?: string;
}

const LogoutButton: React.FC<LogoutButtonProps> = ({ children, className }) => {
  const router = useRouter();
  const { logout } = useAuth();

  /**
   * @function logout
   * Executes a three-step teardown:
   * 1. Socket Disconnection (State Cleanup)
   * 2. NextAuth Session Invalidation
   * 3. Programmatic Routing
   */
  const handleLogout = async () => {
    try {
      // 1. Manually terminate the socket connection.
      // Crucial for real-time apps to avoid 'zombie' listeners on the client.
      disconnectSocket();

      // 2. Clear the Go-issued session.
      await logout();

      // 3. Clear the client-side route state and return to auth gateway
      router.push("/sign-in");
    } catch (error) {
      console.error("[Logout-button] Sign-out sequence failed: ", error);
    }
  };
  return (
    <Button
      variant="ghost"
      size="icon"
      className={clsx(
        "p-0 h-auto w-auto hover:bg-transparent hover:text-inherit",
        className,
      )}
      onClick={handleLogout}
    >
      {children}
    </Button>
  );
};

export default LogoutButton;
