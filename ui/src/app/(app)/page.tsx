"use client";
import { BookOpen, HardDrive, Users } from "lucide-react";
import Image from "next/image";
import { useRouter } from "next/navigation";
import React from "react";
import ComingSoonRibbon from "@/components/global/coming-soon-ribbon";
import { LandingPage } from "@/landing/LandingPage";

export default function Home() {
  const router = useRouter();
  return <LandingPage />;
}
