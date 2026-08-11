/**
 * @provider UserProvider
 * @description Synchronizes the Go-issued session with custom user metadata.
 * * ARCHITECTURAL STRENGTHS:
 * 1. Hybrid State Management: Simultaneously updates React Context (for local use) and Redux (for global/persistent use).
 * 2. Request Throttling: Uses a `useRef` guard (`isFetching`) to prevent redundant API calls during rapid component remounts.
 * 3. Lifecycle Routing: Automatically handles redirection logic for unauthenticated users, ensuring protected routes stay secure.
 * 4. Error Resilience: Signs the user out when their record can no longer be resolved.
 */
"use client";

import { useRouter } from "next/navigation";
import type React from "react";
import { createContext, useContext, useEffect, useRef, useState } from "react";
import { useDispatch } from "react-redux";
import { useToast } from "@/components/ui/use-toast";
import api from "@/lib/api/client";
import { useAuth } from "@/lib/auth/auth-provider";
import type { User } from "@/model/user.model";
import {
  CLEAR_USER,
  SET_AUTH_LOADING,
  SET_USER,
} from "@/store/slices/userSlice";

type UserContextType = {
  user: User | null;
  token: string | null;
};

const UserContext = createContext<UserContextType>({
  user: null,
  token: null,
});

export const useUser = () => {
  return useContext(UserContext);
};

interface UserProviderProps {
  children: React.ReactNode;
}

export const UserProvider: React.FC<UserProviderProps> = ({ children }) => {
  const { user: sessionUser, token, isLoading, logout } = useAuth();
  const [profile, setProfile] = useState<User | null>(null);

  const { toast } = useToast();
  const router = useRouter();
  const dispatch = useDispatch();

  const isFetching = useRef(false);

  useEffect(() => {
    if (isLoading) {
      dispatch(SET_AUTH_LOADING());
      return;
    }

    const userId = sessionUser?._id;
    if (!userId) {
      setProfile(null);
      dispatch(CLEAR_USER());
      router.replace("/sign-up");
      return;
    }

    const getUser = async () => {
      if (profile || isFetching.current) return;

      isFetching.current = true;
      try {
        const response = await api.get(`/api/get-user?userId=${userId}`);
        const userData = response.data.data;

        if (!userData) {
          toast({
            title: "Unexpected error",
            description: "An unexpected error happened, please try again",
            variant: "destructive",
          });
          setProfile(null);
          dispatch(CLEAR_USER());
          await logout();
          return;
        }

        setProfile(userData);
        dispatch(
          SET_USER({
            userId,
            status: "authenticated",
            token: token ?? undefined,
          }),
        );
      } catch (error: any) {
        if (error?.response?.status === 404) {
          setProfile(null);
          await logout();
          return;
        }
        toast({
          title: "Error",
          description: "Error while fetching user from the database ",
          variant: "destructive",
        });
        setProfile(null);
        await logout();
      } finally {
        isFetching.current = false;
      }
    };

    getUser();
  }, [toast, sessionUser, token, isLoading, logout, router, dispatch, profile]);

  return (
    <UserContext.Provider value={{ user: profile, token }}>
      {children}
    </UserContext.Provider>
  );
};
