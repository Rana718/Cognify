"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useScrambleText } from "../hooks/useScrambleText";
import { DashboardPreview } from "./Dashboard-preview";
import { CollapsedPreview } from "./Dashboard-preview-parts/Collapsed-Preview";
import { FullscreenPopup } from "./Dashboard-preview-parts/Fullscreen-Popup";

// Floating particle component
const FloatingParticle = ({
  style,
}: { style: React.CSSProperties }) => (
  <div
    className="absolute rounded-full bg-[#63FF9D] pointer-events-none"
    style={style}
  />
);

export const HeroSection = () => {
  const router = useRouter();
  const scrambledTitle = useScrambleText("Think. Learn. Master.", 500);
  const [isExpanded, setIsExpanded] = useState(false);
  const [isPaused, setIsPaused] = useState(false);
  const [showCollapsed, setShowCollapsed] = useState(false);
  const [mounted, setMounted] = useState(false);

  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setMounted(true);
  }, []);

  useEffect(() => {
    const checkSize = () => {
      if (containerRef.current) {
        setShowCollapsed(containerRef.current.offsetWidth < 750);
      }
    };
    checkSize();
    const observer = new ResizeObserver(checkSize);
    if (containerRef.current) observer.observe(containerRef.current);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const handler = (e: CustomEvent) => setIsPaused(e.detail);
    window.addEventListener("sandbox-pause-change" as any, handler);
    return () =>
      window.removeEventListener("sandbox-pause-change" as any, handler);
  }, []);

  // Static particle definitions (avoids hydration mismatch)
  const particles = [
    { width: 3, height: 3, top: "15%", left: "8%",  opacity: 0.25, animationDelay: "0s",   animationDuration: "6s"  },
    { width: 2, height: 2, top: "30%", left: "92%", opacity: 0.15, animationDelay: "1s",   animationDuration: "8s"  },
    { width: 4, height: 4, top: "65%", left: "5%",  opacity: 0.2,  animationDelay: "2s",   animationDuration: "7s"  },
    { width: 2, height: 2, top: "80%", left: "88%", opacity: 0.3,  animationDelay: "0.5s", animationDuration: "9s"  },
    { width: 3, height: 3, top: "50%", left: "95%", opacity: 0.15, animationDelay: "3s",   animationDuration: "6s"  },
    { width: 2, height: 2, top: "20%", left: "50%", opacity: 0.1,  animationDelay: "1.5s", animationDuration: "10s" },
    { width: 3, height: 3, top: "70%", left: "60%", opacity: 0.12, animationDelay: "4s",   animationDuration: "8s"  },
    { width: 2, height: 2, top: "40%", left: "18%", opacity: 0.18, animationDelay: "2.5s", animationDuration: "7s"  },
  ];

  return (
    <section
      id="hero-section"
      className="relative isolate flex flex-col items-center justify-center bg-[#050A0A] px-4 sm:px-6 py-24 text-center overflow-hidden min-h-screen"
    >
      {/* Animated Background Orbs — no green circle */}
      <div
        className="absolute bottom-[10%] right-[10%] -z-10 h-[35vw] w-[35vw] rounded-full bg-blue-500 opacity-[0.03] blur-[150px] animate-pulse [animation-delay:2s]"
      />
      <div
        className="absolute top-[50%] left-[50%] -translate-x-1/2 -translate-y-1/2 -z-10 h-[20vw] w-[20vw] rounded-full bg-purple-600 opacity-[0.03] blur-[100px] animate-pulse [animation-delay:4s]"
      />

      {/* Floating Particles */}
      {mounted && particles.map((p, i) => (
        <FloatingParticle
          key={i}
          style={{
            width:  p.width,
            height: p.height,
            top:    p.top,
            left:   p.left,
            opacity: p.opacity,
            animationName: "bounce",
            animationDelay: p.animationDelay,
            animationDuration: p.animationDuration,
            animationIterationCount: "infinite",
            animationTimingFunction: "ease-in-out",
            zIndex: 0,
          }}
        />
      ))}

      {/* Subtle grid overlay */}
      <div
        className="absolute inset-0 -z-10 opacity-[0.02]"
        style={{
          backgroundImage:
            "linear-gradient(#63FF9D 1px, transparent 1px), linear-gradient(90deg, #63FF9D 1px, transparent 1px)",
          backgroundSize: "80px 80px",
          maskImage: "radial-gradient(ellipse 80% 60% at 50% 50%, black, transparent)",
        }}
      />

      {/* Main Heading with Scramble */}
      <h1
        className="max-w-5xl text-4xl sm:text-6xl md:text-8xl lg:text-9xl font-extrabold tracking-tighter text-white animate-in fade-in slide-in-from-bottom-8 duration-1000"
      >
        Notes that
        <br />
        <span
          className="bg-gradient-to-r from-[#63FF9D] via-emerald-400 to-[#63FF9D] bg-clip-text text-transparent font-mono min-h-[1.2em] inline-block"
        >
          {scrambledTitle}
        </span>
      </h1>

      {/* Subtext Fade */}
      <p
        className="mt-6 md:mt-8 max-w-xl md:max-w-2xl text-sm sm:text-base md:text-lg leading-relaxed text-gray-500 animate-in fade-in slide-in-from-bottom-4 duration-1000 delay-300"
      >
        The block-based workspace that turns your notes into action.
        Auto-generate flashcards, visualize concept graphs, and extract
        knowledge from PDFs—all in one place.
      </p>

      {/* Stat pills */}
      <div
        className="mt-8 flex flex-wrap justify-center gap-3 animate-in fade-in slide-in-from-bottom-4 duration-1000 delay-400"
      >
        {[
          { label: "Block-based editor" },
          { label: "AI Flashcards" },
          { label: "Realtime collab" },
          { label: "PDF import" },
        ].map((pill) => (
          <span
            key={pill.label}
            className="px-3 py-1 rounded-full border border-white/10 bg-white/[0.03] text-[11px] font-medium text-zinc-400 tracking-wide"
          >
            {pill.label}
          </span>
        ))}
      </div>

      {/* CTA Interaction */}
      <div
        className="mt-10 md:mt-12 flex flex-col items-stretch gap-4 md:gap-5 sm:flex-row animate-in w-full sm:w-auto px-6 sm:px-0 fade-in zoom-in duration-1000 delay-500 sm:items-center"
      >
        <button
          className="group relative flex items-center gap-3 rounded-2xl bg-[#63FF9D] px-8 md:px-10 py-4 md:py-5 font-black text-black transition-all hover:scale-105 hover:shadow-[0_0_40px_rgba(99,255,157,0.4)] uppercase text-[11px] md:text-[12px] tracking-widest"
          onClick={() => router.push("/sign-up")}
        >
          Start Growing for free
          <span className="transition-transform group-hover:translate-x-1">
            →
          </span>
        </button>
      </div>

      {/* Dashboard 3D Entrance */}
      <div
        ref={containerRef}
        className="relative mt-12 md:mt-24 w-full max-w-[95vw] md:max-w-6xl mx-auto px-4 [perspective:2000px] animate-in fade-in slide-in-from-bottom-12 duration-1000 delay-700"
      >
        <div
          className="absolute -inset-4 md:-inset-10 bg-[#63FF9D] opacity-[0.02] blur-[80px] md:blur-[120px] rounded-full"
        />

        <div
          className="relative rounded-2xl border border-white/10 bg-[#080C0C]/80 backdrop-blur-3xl p-1 md:p-1.5 shadow-2xl transition-all duration-1000 ease-out md:[transform:rotateX(15deg)_translateY(20px)] md:hover:[transform:rotateX(0deg)_translateY(0px)] [transform:rotateX(0deg)_translateY(0px)]"
        >
          {/* Hint badge */}
          <div className="flex flex-col items-center mb-6 animate-bounce">
            <div
              className="px-4 py-2 bg-[#63FF9D]/10 border border-[#63FF9D]/20 rounded-full"
            >
              <p
                className="text-[#63FF9D] text-[10px] font-black uppercase tracking-widest"
              >
                {showCollapsed
                  ? "Tap Expand to try it yourself"
                  : "Move your pointer inside to take control & try it yourself"}
              </p>
            </div>
          </div>

          {/* Sandbox title bar — no green dot */}
          {!showCollapsed && (
            <div className="flex items-center justify-between px-2 mb-4">
              <div className="flex items-center gap-3">
                <h3
                  className="text-white font-black uppercase tracking-widest text-xs"
                >
                  Studysprout Sandbox
                  <span className="text-gray-500 font-medium ml-2">
                    — Interactive Playground
                  </span>
                </h3>
              </div>
              <div className="flex items-center gap-3">
                <div
                  className={`text-[10px] font-bold transition-all duration-500 
                                    ${
                                      isPaused
                                        ? "text-[#63FF9D] opacity-100"
                                        : "text-orange-600 opacity-75"
                                    }`}
                >
                  {isPaused ? "MANUAL OVERRIDE ACTIVE" : "AI GUIDE RUNNING"}
                </div>
              </div>
            </div>
          )}

          <div className="p-1 md:p-1.5">
            {showCollapsed ? (
              <CollapsedPreview
                onExpand={() => setIsExpanded(true)}
                isPaused={isPaused}
                heading="Interactive Demo"
                subHeading="Click to experience the full sandbox"
                type="sandbox"
              />
            ) : (
              <DashboardPreview />
            )}
          </div>
        </div>
      </div>

      {/* Fullscreen Popup */}
      <FullscreenPopup
        isOpen={isExpanded}
        onClose={() => setIsExpanded(false)}
        isPaused={isPaused}
        sandboxContent={<DashboardPreview isExpanded={true} />}
        naturalWidth={1200}
        naturalHeight={740}
        type="sandbox"
      />
    </section>
  );
};
