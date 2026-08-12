/**
 * SIGN-IN PAGE
 * ------------
 * Role: Entry point for user authentication
 * * Features:
 * 1. Form Management: Uses React Hook Form + Zod for client-side validation
 * 2. Multi-Provider Auth: Supports standard Credentials (Email/Username) and OAuth(Google/Github)
 * 3. Feedback: Integration with shadcn/ui Toast for error/success reporting.
 * 4. UX: Handles loading states and prevents double-submission via 'isSubmitting'.
 */
"use client";
import { zodResolver } from "@hookform/resolvers/zod";
import { Code2, Globe, Loader2, Lock, Mail } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { isAxiosError } from "axios";
import type * as z from "zod";
import { Button } from "@/components/ui/button";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { useToast } from "@/components/ui/use-toast";
import { Footer } from "@/landing/components/Footer";
import { API_URL } from "@/lib/api/client";
import { useAuth } from "@/lib/auth/auth-provider";
import { signInSchema } from "@/schemas/signInSchema";

const SignIn = () => {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { toast } = useToast();
  const router = useRouter();
  const { login } = useAuth();
  const form = useForm<z.infer<typeof signInSchema>>({
    resolver: zodResolver(signInSchema),
    defaultValues: {
      identifier: "",
      password: "",
    },
  });
  useEffect(() => {
    const oauthError = new URLSearchParams(window.location.search).get(
      "oauth_error",
    );
    if (!oauthError) return;
    toast({
      title: "Social sign-in failed",
      description: oauthError.replaceAll("_", " "),
      variant: "destructive",
    });
    router.replace("/sign-in");
  }, [router, toast]);

  const onSubmit = async (data: z.infer<typeof signInSchema>) => {
    try {
      setIsSubmitting(true);
      await login(data.identifier, data.password);
      router.replace("/dashboard");
    } catch (error: unknown) {
      toast({
        title: "Login Error",
        description:
          (isAxiosError(error) && error.response?.data?.message) ||
          "Unable to sign in",
        variant: "destructive",
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <main
      className="relative min-h-screen bg-gradient-to-br from-[#03001a] via-[#0d0022] to-[#050A0A] flex flex-col items-center justify-start lg:justify-center pt-24 sm:pt-28 lg:pt-12 px-4 sm:px-8 lg:px-12 pb-0 overflow-y-auto lg:overflow-hidden"
    >
      {/* Brand Navigation - Top left anchor */}
      <div className="absolute top-8 left-8 sm:top-12 sm:left-12 z-[110]">
        <Link
          href="/"
          className="flex items-center gap-2 group transition-all active:scale-95"
        >
          <div className="w-8 h-8 rounded-lg bg-[#63FF9D]/10 flex items-center justify-center border border-[#63FF9D]/20 group-hover:border-[#63FF9D]/50 transition-colors">
            <div className="w-2 h-2 rounded-full bg-[#63FF9D] animate-pulse" />
          </div>
          <span className="text-[#63FF9D] font-black text-xl tracking-tighter group-hover:text-white transition-colors">
            Studysprout
          </span>
        </Link>
      </div>

      {/* Background Decorative Layers */}
      <div className="absolute inset-0 z-0 pointer-events-none">
        {/* Animated gradient orbs */}
        <div className="absolute top-[-20%] left-[-20%] h-[700px] w-[700px] rounded-full bg-purple-700 opacity-[0.15] blur-[140px] animate-ambient-float" />
        <div className="absolute bottom-[-20%] right-[-20%] h-[600px] w-[600px] rounded-full bg-[#63FF9D] opacity-[0.1] blur-[130px] animate-ambient-pulse" />
        <div className="absolute top-[30%] right-[20%] h-[400px] w-[400px] rounded-full bg-cyan-500 opacity-[0.08] blur-[120px] animate-ambient-connect" />

      </div>
      {/* Background Decorative Blur */}
      <div className="absolute top-1/2 left-1/4 -z-10 h-[500px] w-[500px] rounded-full bg-[#63FF9D]/5 blur-[120px] animate-pulse" />

      <div
        className="w-full max-w-6xl flex flex-col lg:flex-row items-center gap-12 lg:gap-24 flex-1 mb-20"
      >
        {/* Left side: Brand Copy */}
        <div className="flex-1 space-y-8 animate-in fade-in slide-in-from-left-8 duration-1000">
          <h1 className="text-5xl sm:text-7xl font-extrabold text-white leading-tight tracking-tighter">
            Cultivate your <br />
            <span className="text-[#63FF9D]">Intellect.</span>
          </h1>

          <p className="text-gray-500 text-lg max-w-md leading-relaxed">
            Access the world&apos;s most advanced neural learning environment.
            Where collective intelligence meets organic cognitive growth.
          </p>
        </div>

        {/* Right side: Modern Auth Form */}
        <div className="w-full max-w-md animate-in fade-in slide-in-from-right-8 duration-1000 delay-200">
          <div className="bg-[#080C0C]/50 backdrop-blur-3xl border border-white/10 rounded-[2.5rem] p-8 sm:p-12 shadow-2xl relative">
            <header className="mb-10">
              <h2 className="text-3xl font-bold text-white mb-2">
                Welcome Back
              </h2>
              <p className="text-gray-500 text-sm">
                Continue your journey through the greenhouse.
              </p>
            </header>

            {/* Preserving your existing Form logic */}
            <Form {...form}>
              <form
                onSubmit={form.handleSubmit(onSubmit)}
                className="space-y-6"
              >
                {/* Identifier Field */}
                <div className="space-y-2">
                  <label htmlFor="identifier" className="text-[10px] font-black text-gray-600 uppercase tracking-widest px-1">
                    Email Address
                  </label>
                  <FormField
                    name="identifier"
                    control={form.control}
                    render={({ field }) => (
                      <FormItem className="space-y-0">
                        <FormControl>
                          <Input
                            {...field}
                            id="identifier"
                            icon={<Mail size={16} className="text-gray-500" />}
                            placeholder="username or email"
                            className="w-full max-w-[420px] bg-white/[0.06] border-white/25 rounded-2xl py-7 pl-14 pr-6 text-base text-white focus-visible:ring-[#63FF9D]/50 focus-visible:border-[#63FF9D]/40 transition-all placeholder:text-gray-500 shadow-[inset_0_0_20px_rgba(0,0,0,0.3)]"
                          />
                        </FormControl>
                        <FormMessage className="text-[10px] mt-1 ml-2 text-red-500 font-bold uppercase tracking-widest" />
                      </FormItem>
                    )}
                  />
                </div>

                {/* Password Field with Isolated Header */}
                <div className="space-y-2">
                  <div className="flex justify-between items-center px-1 mb-2">
                    <label htmlFor="password" className="text-[10px] font-black text-gray-600 uppercase tracking-widest">
                      Password
                    </label>
                    <Link
                      href="/forgot-password"
                      className="text-[10px] font-bold text-[#63FF9D] hover:underline"
                    >
                      Forgot Password?
                    </Link>
                  </div>

                  <FormField
                    name="password"
                    control={form.control}
                    render={({ field }) => (
                      <FormItem className="space-y-0">
                        <FormControl>
                          <Input
                            {...field}
                            id="password"
                            type="password"
                            placeholder="password"
                            icon={<Lock size={16} className="text-gray-500" />}
                            className="w-full max-w-[420px] bg-white/[0.06] border-white/25 rounded-2xl py-7 pl-14 pr-6 text-base text-white focus-visible:ring-[#63FF9D]/50 focus-visible:border-[#63FF9D]/40 transition-all placeholder:text-gray-500 shadow-[inset_0_0_20px_rgba(0,0,0,0.3)]"
                          />
                        </FormControl>
                        <FormMessage className="text-[10px] mt-1 ml-2 text-red-500 font-bold uppercase tracking-widest" />
                      </FormItem>
                    )}
                  />
                </div>

                <Button
                  type="submit"
                  disabled={isSubmitting}
                  className="w-full bg-[#63FF9D] text-black font-black uppercase text-xs tracking-widest py-6 rounded-2xl flex items-center justify-center gap-2 hover:brightness-110 active:scale-95 transition-all shadow-[0_0_30px_rgba(99,255,157,0.2)]"
                >
                  {isSubmitting ? (
                    <Loader2 className="animate-spin" size={16} />
                  ) : (
                    "Sign In"
                  )}
                </Button>
              </form>
            </Form>

            {/* Social Auth Grid */}
            <div className="mt-10">
              <div className="relative flex items-center justify-center mb-8">
                <div className="absolute inset-0 flex items-center">
                  <div className="w-full border-t border-white/5" />
                </div>
                <span className="relative px-4 bg-[#080C0C] text-[10px] font-black text-gray-600 uppercase tracking-widest">
                  Or Continue With
                </span>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <button
                  type="button"
                  onClick={() => {
                    window.location.href = `${API_URL}/api/auth/oauth/google`;
                  }}
                  className="flex items-center justify-center gap-3 bg-white/5 border border-white/10 py-3 rounded-xl hover:bg-white/10 transition-colors"
                >
                  <Globe size={18} className="text-gray-400" />
                  <span className="text-xs font-bold text-gray-300">
                    Google
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => {
                    window.location.href = `${API_URL}/api/auth/oauth/github`;
                  }}
                  className="flex items-center justify-center gap-3 bg-white/5 border border-white/10 py-3 rounded-xl hover:bg-white/10 transition-colors"
                >
                  <Code2 size={18} className="text-gray-400" />
                  <span className="text-xs font-bold text-gray-300">
                    GitHub
                  </span>
                </button>
              </div>
            </div>

            <p className="mt-10 text-center text-xs text-gray-600">
              Don&apos;t have an account?{" "}
              <Link
                href="/sign-up"
                className="text-[#63FF9D] font-bold hover:underline"
              >
                Sign Up
              </Link>
            </p>
          </div>
        </div>
      </div>

      {/* Responsive Footer with Top Margin Spacer */}
      <div className="w-screen -mx-4 sm:-mx-8 lg:-mx-12 mt-auto">
        <Footer />
      </div>
    </main>
  );
};

export default SignIn;
