"use client";

import { useRouter } from "next/navigation";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import api, { readToken, writeToken } from "@/lib/api/client";
import type { User } from "@/model/user.model";

type AuthState = {
  user: User | null;
  token: string | null;
  isLoading: boolean;
  login: (identifier: string, password: string) => Promise<User>;
  logout: () => Promise<void>;
  refresh: () => Promise<void>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  const refresh = useCallback(async () => {
    try {
      const { data } = await api.get("/api/auth/session");
      setUser(data?.data?.user ?? null);
    } catch {
      setUser(null);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    setToken(readToken());
    refresh();
  }, [refresh]);

  const login = useCallback(async (identifier: string, password: string) => {
    const { data } = await api.post("/api/auth/login", {
      identifier,
      password,
    });
    if (!data?.success) {
      throw new Error(data?.message ?? "Sign in failed");
    }

    const session = data.data;
    writeToken(session.accessToken);
    setToken(session.accessToken);
    setUser(session.user);
    setIsLoading(false);
    return session.user as User;
  }, []);

  const logout = useCallback(async () => {
    try {
      await api.post("/api/auth/logout");
    } finally {
      writeToken(null);
      setToken(null);
      setUser(null);
      router.push("/sign-in");
    }
  }, [router]);

  const value = useMemo(
    () => ({ user, token, isLoading, login, logout, refresh }),
    [user, token, isLoading, login, logout, refresh],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside <AuthProvider>");
  }
  return ctx;
}
