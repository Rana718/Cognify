"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useWorkspaceActivity } from "@/hooks/useWorkspaceActivity";
import { ActivityCard } from "./activity-card";

interface RecentActivityProps {
  workspaceId: string;
}

export const RecentActivity = ({ workspaceId }: RecentActivityProps) => {
  const router = useRouter();
  const { getRecentActivity, events, loading } =
    useWorkspaceActivity(workspaceId);

  useEffect(() => {
    getRecentActivity(4);
  }, [workspaceId]);

  return (
    <div className="text-white">
      <div className="flex justify-between items-center mb-3">
        <h2 className="text-sm font-semibold">Recent Activity</h2>
        {events.length !== 0 && (
          <button
            onClick={() => router.push(`/dashboard/${workspaceId}/activity`)}
            className="text-[12px] text-purple-400 hover:text-purple-300 transition-colors font-medium"
          >
            View All
          </button>
        )}
      </div>

      {loading ? (
        <div className="text-zinc-600 text-xs">Loading...</div>
      ) : events.length === 0 ? (
        <div className="bg-zinc-900/40 rounded-lg py-6 px-4 text-center text-zinc-600 text-xs">
          No activity yet. Start editing files or reviewing flashcards!
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3 w-full">
          {events.map((event) => (
            <div key={event._id} className="flex min-w-0 h-full">
              <ActivityCard event={event} />
            </div>
          ))}
        </div>
      )}
    </div>
  );
};
