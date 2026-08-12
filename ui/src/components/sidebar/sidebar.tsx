/**
 * @component Sidebar
 * @description The primary navigation controller for the application.
 * It synchronizes global workspace state with the UI and handles the logic
 * for a collapsible "Revision Mode" sidebar.
 * * Key Functionality:
 * - Redux Synchronization: Selects workspaces, current folder context, and nested folder structures.
 * - Dynamic Layout: Responds to `isRevisionSidebarOpen` from the Revision Provider to toggle width (80px vs 280px).
 * - Safety Logic: Implements automated redirection to `/dashboard` if workspace errors occur.
 * - Performance: Uses memoized selector factories (`makeSelectFolders`) to optimize nested list rendering.
 */
"use client";

import { useRouter } from "next/navigation";
import type React from "react";
import { useMemo } from "react";
import { useSelector } from "react-redux";
import { twMerge } from "tailwind-merge";
import { useRevisionSidebar } from "@/lib/providers/revision-sidebar-provider";
import { makeSelectFolders } from "@/store/selectors/folderSelector";
import {
  selectCurrentWorkspace,
  selectWorkspaceError,
  selectWorkspaceLoading,
  selectWorkspaces,
} from "@/store/selectors/workspaceSelector";
import type { RootState } from "@/store/store";
import type { ReduxFolder } from "@/types/state.type";
import { ScrollArea } from "../ui/scroll-area";
import FoldersDropdownList from "./folders-dropdown-list";
import NativeNavigation from "./native-navigation";
import SidebarExpandButton from "./sidebar-expand-button";
import UserCard from "./user-card";
import WorkspaceDropdown from "./workspace-dropdown";

interface SidebarProps {
  params: { workspaceId: string };
  className?: string;
}

const Sidebar: React.FC<SidebarProps> = ({ params, className }) => {
  const router = useRouter();

  // --- WORKSPACE STATE ---
  const workspaces = useSelector(selectWorkspaces);
  const currentWorkspace = useSelector(selectCurrentWorkspace);
  const workspaceLoading = useSelector(selectWorkspaceLoading);
  const workspaceError = useSelector(selectWorkspaceError);

  const workspaceId = params.workspaceId;
  const isWorkspaceSynced = currentWorkspace?._id === workspaceId;
  // --- FOLDER STATE ---
  // Using a memoized selector factory to handle folder retrieval for the specific active workspace
  const selectFolders = useMemo(makeSelectFolders, []);
  const EMPTY_FOLDER: ReduxFolder[] = [];

  const folders = useSelector((state: RootState) =>
    workspaceId ? selectFolders(state, workspaceId) : EMPTY_FOLDER,
  );

  // --- UI/UX STATE ---
  // Controls the "Collapsed" state when the user is in Revision/Study mode
  const { isRevisionSidebarOpen } = useRevisionSidebar();

  /** * @guard Error Handling
   * Redirects the user back to the main dashboard if a workspace fails to load
   * or an invalid ID is provided in the URL.
   */
  if (workspaceError) {
    router.replace("/dashboard");
    return null;
  }

  /**
   * @render LoadingState
   * Prevents UI flickering by showing a clean skeleton/loading aside while
   * workspace metadata is being hydrated from Redux.
   */
  if (workspaceLoading || !isWorkspaceSynced) {
    return (
      <aside
        className={twMerge(
          "hidden sm:flex sm:flex-col shrink-0 p-4 gap-4 justify-between",
          "w-[240px] md:w-[260px] bg-[#080C0C] border-r border-white/5 h-full",
          className,
        )}
      >
        <div className="flex flex-col gap-2 mt-2">
          {[...Array(5)].map((_, i) => (
            <div key={i} className="h-6 bg-zinc-800/40 rounded-md animate-pulse" />
          ))}
        </div>
      </aside>
    );
  }

  // check for user, check for folders, check for error, get all the workspaces which is private collaborating
  // and shared workspaces
  return (
    <aside
      className={twMerge(
        `hidden sm:flex flex-col shrink-0 p-3 gap-3 justify-between
         transition-all duration-300 bg-[#080C0C] border-r border-white/5 h-full
         ${isRevisionSidebarOpen ? "w-[64px]" : "w-[240px] md:w-[260px]"}`,
        className,
      )}
    >
      <div className="flex-1 flex flex-col min-h-0">
        {workspaces.length > 0 && currentWorkspace ? (
          <>
            {/* Expansion Trigger: Allows users to toggle sidebar width */}
            <SidebarExpandButton />

            {/* Workspace Selector: Only visible in expanded mode for better UX */}
            {!isRevisionSidebarOpen && (
              <WorkspaceDropdown
                workspaces={workspaces}
                defaultValue={currentWorkspace}
              />
            )}

            {/* Main Navigation: Links to Home, Trash, and Settings */}
            <NativeNavigation myWorkspaceId={params.workspaceId} />

            {/* Hierarchical Folder List: Wrapped in ScrollArea for deep structures */}
            <ScrollArea
              // className="overflow-scroll relative h-[450px]"
              className="flex-1 overflow-y-auto mt-4 pr-2 custom-scrollable"
            >
              <div
                className="w-full pointer-events-none absolute bottom-0 h-20 bg-gradient-to-t from-[#080C0C] to-transparent z-40"
              />
              <FoldersDropdownList
                workspaceFolders={folders || []}
                workspaceId={params.workspaceId}
                usedWhere="sidebar"
              />
            </ScrollArea>
          </>
        ) : (
          <p>Loading workspaces...</p>
        )}
      </div>

      {/* Profile & Account Settings: Fixed to the bottom of the sidebar */}
      <UserCard />
    </aside>
  );
};

export default Sidebar;
