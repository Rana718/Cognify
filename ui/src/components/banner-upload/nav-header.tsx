"use client";

import { usePathname } from "next/navigation";
import type React from "react";
import { useMemo } from "react";
import { useSelector } from "react-redux";
import { useDir } from "@/hooks/useDir";
import { useTitleEditing } from "@/hooks/useTitleEditing";
import {
  selectCurrentFolder,
  selectFolderById,
} from "@/store/selectors/folderSelector";
import { selectCurrentWorkspace } from "@/store/selectors/workspaceSelector";
import type { RootState } from "@/store/store";
import type {
  ReduxFile,
  ReduxFolder,
  ReduxWorkSpace,
} from "@/types/state.type";
import Feedback from "../feedback/feedback";
import { NotificationCenter } from "../notifications/notification-center";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import WorkspaceAccessControl from "../workspace/workspace-access-control";

interface NavHeaderProps {
  dirDetails: ReduxWorkSpace | ReduxFolder | ReduxFile;
  fileId: string;
  dirType: "workspace" | "folder" | "file";
}

export const NavHeader: React.FC<NavHeaderProps> = ({
  dirDetails,
  dirType,
  fileId,
}) => {
  // --- REDUX SELECTORS ---
  const currentWorkspace = useSelector(selectCurrentWorkspace);
  const currentFolder = useSelector(selectCurrentFolder);

  // Determines parent folder context specifically for 'file' types to build breadcrumbs accurately
  const parentFolderId =
    dirType === "file" ? (dirDetails as ReduxFile).folderId : undefined;

  // Using existing selector to find the specific folder in the nested Redux State
  const parentFolder = useSelector((state: RootState) =>
    currentWorkspace?._id && parentFolderId
      ? selectFolderById(state, currentWorkspace._id, parentFolderId)
      : null,
  );

  const pathname = usePathname();

  const isEditable = !dirDetails.inTrash;

  // --- CUSTOM HOOKS ---
  // Logic for handling title input, debouncing, and server-side syncing
  const { isCurrentlyEditingThisItem, displayedTitle } = useTitleEditing({
    id: fileId,
    dirType,
    originalTitle: dirDetails?.title,
  });

  // Directory-level operations (Restore, Delete, Icon/Banner updates)
  const { details, isLoading, isSaving, handleDelete, handleRestore } = useDir({
    dirType,
    dirId: fileId,
    currentWorkspaceId: currentWorkspace?._id,
    currentFolderId: (dirDetails as ReduxFile).folderId || currentFolder?._id,
    currentFileId: dirType === "file" ? fileId : undefined,
  });

  // Fallback logic ensuring the UI stays reactive during optimistic updates
  const effectiveDetails = details || dirDetails;

  /**
   * @memoized breadcrumbs
   * High-performance calculation of the navigation path.
   * Combines Workspace > Folder > File titles and icons
   */
  const breadCrumbsData = useMemo(() => {
    if (!pathname || !currentWorkspace) return null;

    // 1. Resolve Workspace
    const workspaceTitle = currentWorkspace.title || "";
    const workspaceIcon = currentWorkspace.iconId || "";

    // 2. Resolve Folder breadcramp
    let folderObj: ReduxFolder | null = null;
    if (dirType === "file") {
      folderObj = parentFolder;
    } else if (dirType === "folder") {
      folderObj = effectiveDetails as ReduxFolder;
    }

    let folderTitle = folderObj?.title ?? "";
    const folderIcon = folderObj?.iconId ?? "";

    // Reflects real-time title changes if the folder is currently being edited
    if (dirType === "folder" && isCurrentlyEditingThisItem) {
      folderTitle = displayedTitle ?? "";
    }

    // 3. Resolve File breadcramp
    let fileTitle = "";
    let fileIcon = "";
    if (dirType === "file") {
      fileTitle = effectiveDetails.title ?? "";
      fileIcon = effectiveDetails.iconId ?? "";
      if (isCurrentlyEditingThisItem) {
        fileTitle = displayedTitle ?? "";
      }
    }

    return {
      workspace: { title: workspaceTitle, icon: workspaceIcon },
      folder: folderTitle ? { title: folderTitle, icon: folderIcon } : null,
      file: fileTitle ? { title: fileTitle, icon: fileIcon } : null,
    };
  }, [
    pathname,
    currentWorkspace,
    dirType,
    isCurrentlyEditingThisItem,
    displayedTitle,
    effectiveDetails,
    parentFolder,
  ]);

  // --- RENDER LOGIC ---
  if (isLoading || !effectiveDetails) {
    return (
      <div className="flex justify-center items-center h-full">
        Loading {dirType} details...
      </div>
    );
  }
  const data = effectiveDetails as ReduxWorkSpace & ReduxFolder & ReduxFile;

  return (
    <div className="w-full border-b border-white/5 bg-[#0a0a0b] select-none sticky top-0 z-30">
      {data?.inTrash && (
        <article className="w-full py-2 px-4 bg-[#EB5757] flex flex-col sm:flex-row justify-center items-center gap-2 sm:gap-4 text-center">
          <span className="text-white text-xs font-medium">
            This {dirType} is in Trash.
          </span>
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              className="bg-transparent border-white text-white h-6 px-2 hover:bg-white hover:text-[#EB5757] text-xs"
              onClick={handleRestore}
              disabled={isLoading || !data}
            >
              Restore
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="bg-transparent border-white text-white h-6 px-2 hover:bg-white hover:text-[#EB5757] text-xs"
              onClick={() => handleDelete()}
              disabled={isLoading || !data}
            >
              Delete
            </Button>
          </div>
          <span className="text-xs text-white/80">{data.inTrash}</span>
        </article>
      )}

      {/* Breadcrumb bar */}
      <div className="w-full h-12 px-4 sm:px-5 flex items-center justify-between gap-3">
        <div className="flex-1 min-w-0 flex items-center gap-x-1 text-xs font-medium text-zinc-400">
          {breadCrumbsData && (
            <>
              <div className="flex items-center gap-x-1 shrink-0 max-w-[90px] sm:max-w-[140px]">
                <span className="text-sm leading-none">{breadCrumbsData.workspace.icon}</span>
                <span className="truncate">{breadCrumbsData.workspace.title}</span>
              </div>

              {breadCrumbsData.folder && (
                <>
                  <span className="text-zinc-700 shrink-0">/</span>
                  <div className="flex items-center gap-x-1 min-w-0 max-w-[80px] sm:max-w-[130px]">
                    <span className="text-sm leading-none">{breadCrumbsData.folder.icon}</span>
                    <span className="truncate text-zinc-500">{breadCrumbsData.folder.title}</span>
                  </div>
                </>
              )}

              {breadCrumbsData.file && (
                <>
                  <span className="text-zinc-700 shrink-0">/</span>
                  <div className="flex items-center gap-x-1 min-w-0 max-w-[100px] sm:max-w-[180px]">
                    <span className="text-sm leading-none">{breadCrumbsData.file.icon}</span>
                    <span className="truncate text-white font-semibold">{breadCrumbsData.file.title}</span>
                  </div>
                </>
              )}
            </>
          )}
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <Feedback editable={isEditable} />
          <Badge
            variant="secondary"
            className={`hidden xs:inline-flex h-5 px-1.5 text-[10px] font-medium border-none text-white transition-colors
              ${isSaving ? "bg-orange-600" : "bg-emerald-600"}`}
          >
            {isSaving ? "Saving..." : "Saved"}
          </Badge>
          <span className="w-px h-4 bg-zinc-700 shrink-0" aria-hidden="true" />
          <NotificationCenter />
          <WorkspaceAccessControl
            workspaceId={currentWorkspace?._id!}
            editable={isEditable}
          />
        </div>
      </div>
    </div>
  );
};
