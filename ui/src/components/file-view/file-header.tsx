/**
 * FILE PAGE HEADER
 * ----------------
 * Displays the file title prominently at the top of the file editor.
 */

"use client";

import { FileText, Pencil, Trash2 } from "lucide-react";
import { useCallback, useState } from "react";
import { useDispatch } from "react-redux";
import { useClickDifferentiator } from "@/hooks/useClickDifferentiator";
import { useFile } from "@/hooks/useFile";
import { useTitleEditing } from "@/hooks/useTitleEditing";
import { useUser } from "@/lib/providers/user-provider";
import type { File as MongooseFile } from "@/model/file.model";
import { MARK_ACTIVITY_STALE } from "@/store/slices/activitySlice";
import type { ReduxFile } from "@/types/state.type";
import { useToast } from "../ui/use-toast";

interface FileHeaderProps {
  currentFile: ReduxFile;
  workspaceName?: string;
  folderName?: string;
  documentMasteryPct?: number;
}

export const FileHeader = ({
  currentFile,
  workspaceName,
  folderName,
  documentMasteryPct,
}: FileHeaderProps) => {
  const { user } = useUser();
  const { updateFile } = useFile();
  const { toast } = useToast();
  const dispatch = useDispatch();

  const [isEditingLocally, setIsEditingLocally] = useState(false);

  const handleEditingStop = useCallback(() => {
    setIsEditingLocally(false);
  }, []);

  const {
    isCurrentlyEditingThisItem: isEditing,
    displayedTitle,
    handleStartEditing: handleStartEditingFromHook,
    handleKeyDown,
    handleTitleChange,
    inputRef,
    handleInputBlur,
    handleInputFocus,
  } = useTitleEditing({
    id: currentFile._id,
    dirType: "file",
    originalTitle: currentFile.title,
    isEditingLocally,
    onEditingStop: handleEditingStop,
  });

  const startEditing = useCallback(() => {
    setIsEditingLocally(true);
    handleStartEditingFromHook();
  }, [handleStartEditingFromHook]);

  const { handleMouseClickInterception } = useClickDifferentiator({
    onSingleClickAction: () => {
      return;
    },
    onDoubleClickAction: () => {
      if (!isEditing) startEditing();
    },
  });

  const moveFolderToTrash = async (e: React.MouseEvent) => {
    e.stopPropagation();
    const username = user?.username;
    const trashValue = `Deleted by ${username}`;
    const updatedFile: Partial<MongooseFile> = {
      inTrash: trashValue,
    };
    try {
      const result = await updateFile(currentFile._id, updatedFile);
      if (!result.success) {
        // Check result.success for hook's return
        toast({
          title: "Failed to move file to trash ",
          description: "Please try again later",
          variant: "destructive",
        });
      } else {
        dispatch(MARK_ACTIVITY_STALE());
        toast({
          title: "File moved to trash successfully",
          description: "Keep it safe",
        });
      }
    } catch (error) {
      console.error("Error while moving file to the trash", error);
      toast({
        title: "Error while moving file to the trash ",
        description: "Please try again later",
        variant: "destructive",
      });
    }
  };
  return (
    <div className="flex items-start gap-3 min-w-0">
      {/* File icon */}
      <div className="w-10 h-10 rounded-xl bg-purple-900/30 border border-purple-500/20 flex items-center justify-center flex-shrink-0 mt-0.5">
        <FileText className="w-5 h-5 text-purple-400" />
      </div>

      <div className="flex flex-col min-w-0 flex-1 group">
        <div
          onClick={handleMouseClickInterception}
          className="flex items-center gap-x-2 w-full min-w-0"
        >
          {isEditing ? (
            <input
              ref={inputRef}
              type="text"
              value={typeof displayedTitle === "string" ? displayedTitle : ""}
              onChange={handleTitleChange}
              onBlur={handleInputBlur}
              onFocus={handleInputFocus}
              onKeyDown={handleKeyDown}
              onClick={(e) => e.stopPropagation()}
              onDoubleClick={(e) => e.stopPropagation()}
              className="text-xl sm:text-2xl font-bold text-white bg-zinc-900 outline-hidden border border-purple-500/50 rounded-lg px-3 py-1 w-full max-w-xl"
            />
          ) : (
            <>
              <h1 className="text-xl sm:text-2xl font-bold text-white tracking-tight leading-tight truncate cursor-pointer">
                {String(currentFile.title) || currentFile.title || "Untitled"}
              </h1>
              <button
                onClick={(e) => { e.stopPropagation(); if (!isEditing) startEditing(); }}
                className="p-1 rounded text-zinc-600 hover:text-white hover:bg-zinc-800 transition-all sm:opacity-0 sm:group-hover:opacity-100 opacity-100 shrink-0"
              >
                <Pencil size={13} />
              </button>
              <button
                onClick={moveFolderToTrash}
                className="p-1 rounded text-red-400/70 hover:text-white hover:bg-red-500/20 transition-all sm:opacity-0 sm:group-hover:opacity-100 opacity-100 shrink-0"
              >
                <Trash2 size={13} />
              </button>
            </>
          )}
        </div>
        <p className="text-[10px] font-semibold tracking-widest uppercase text-white/30 mt-0.5">
          FILE
          {folderName && <><span className="mx-1">·</span>{folderName}</>}
          {workspaceName && <><span className="mx-1">·</span>{workspaceName}</>}
        </p>
      </div>
    </div>
  );
};
