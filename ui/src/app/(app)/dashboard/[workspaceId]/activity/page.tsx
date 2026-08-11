import { ActivityFeed } from "@/components/workspace-view/acitivity-feed";

interface ActivityPageProps {
  params: Promise<{ workspaceId: string }>;
}
export default async function ActivityPage({ params }: ActivityPageProps) {
  const { workspaceId } = await params;
  return (
    <main className="min-h-[100vh] bg-[#0b0b0c] text-[#e2e2f0]">
      <ActivityFeed workspaceId={workspaceId} />
    </main>
  );
}
