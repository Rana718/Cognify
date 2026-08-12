"use client";

import type { LucideIcon } from "lucide-react";

interface StatsCardProps {
  title: string;
  value: string;
  subValue: string;
  icon: LucideIcon;
  iconColor?: string;
}

export const StatsCard = ({
  title,
  value,
  subValue,
  icon: Icon,
  iconColor,
}: StatsCardProps) => {
  return (
    <div className="w-full bg-[#111318] border border-white/5 p-4 rounded-xl flex flex-col gap-y-3">
      <div className="flex justify-between items-start">
        <span className="text-[10px] font-bold text-zinc-500 tracking-widest uppercase">
          {title}
        </span>
        <Icon className={`w-4 h-4 ${iconColor || "text-zinc-400"}`} />
      </div>
      <div className="flex flex-col gap-y-0.5">
        <h2 className="text-2xl font-bold text-white leading-tight">{value}</h2>
        <span className="text-[11px] text-zinc-500 font-medium">{subValue}</span>
      </div>
    </div>
  );
};
