"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { IconUser } from "@tabler/icons-react";
import type { AxiosError } from "axios";
import { Code2, Globe, Loader2, Lock, Mail } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { useDebounceCallback } from "usehooks-ts";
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
import api, { API_URL } from "@/lib/api/client";
import { signUpSchema } from "@/schemas/signUpSchema";
import type { ApiResponse } from "@/types/api.interface";

const SignUp = () => {
  const [username, setUsername] = useState("");
  const [usernameAvailable, setUsernameAvailable] = useState("");
  const [isCheckingUsername, setIsCheckingUsername] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const debounce = useDebounceCallback(setUsername, 300);
  const { toast } = useToast();
  const router = useRouter();

  const form = useForm<z.infer<typeof signUpSchema>>({
    resolver: zodResolver(signUpSchema),
    defaultValues: {
      username: "",
      email: "",
      password: "",
    },
  });

  useEffect(() => {
    const checkUsernameUnique = async () => {
      if (username) {
        setIsCheckingUsername(true);
        setUsernameAvailable("");
        try {
          const response = await api.get(
            `/api/check-username-unique?username=${username}`,
          );
          setUsernameAvailable(response.data.message);
        } catch (error) {
          const axiosError = error as AxiosError<ApiResponse<unknown>>;
          setUsernameAvailable(
            axiosError.response?.data.message ||
              "Error while checking username",
          );
        } finally {
          setIsCheckingUsername(false);
        }
      }
    };
    checkUsernameUnique();
  }, [username]);

  const onSubmit = async (data: z.infer<typeof signUpSchema>) => {
    setIsSubmitting(true);
    try {
      const response = await api.post<ApiResponse<unknown>>("/api/sign-up", data);
      toast({
        title: "Sign up successful",
        description: response.data.message,
      });
      router.replace(`/verify/${encodeURIComponent(data.username)}`);
    } catch (error) {
      console.error("Error in sign-up of user", error);
      const axiosError = error as AxiosError<ApiResponse<unknown>>;
      const errorMessage = axiosError.response?.data.message;
      toast({
        title: "Sign up failed",
        description: errorMessage,
        variant: "destructive",
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  return (
    <main
      className="relative min-h-screen bg-[#050A0A] flex flex-col items-center justify-start lg:justify-center pt-24 sm:pt-28 lg:pt-12 px-4 sm:px-6 lg:px-12 pb-0 overflow-x-hidden overflow-y-auto lg:overflow-hidden"
    >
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

      <div className="absolute inset-0 z-0 pointer-events-none">
        {/* Primary Mint Glow */}
        <div className="absolute top-[-10%] left-[-10%] h-[600px] w-[600px] rounded-full bg-[#63FF9D] opacity-[0.08] blur-[120px] animate-pulse" />
        {/* Secondary Blue/Purple Glow for Depth */}
        <div className="absolute bottom-[10%] right-[10%] h-[500px] w-[500px] rounded-full bg-blue-600 opacity-[0.05] blur-[150px] [animation-delay:2s] animate-pulse" />
      </div>
      <div className="absolute top-1/2 left-1/4 -z-10 h-[500px] w-[500px] rounded-full bg-[#63FF9D]/5 blur-[120px] animate-pulse" />

      <div className="w-full max-w-6xl flex flex-col lg:flex-row items-center gap-12 lg:gap-24 flex-1 mb-20">
        <div className="flex-1 space-y-8 animate-in fade-in slide-in-from-left-8 duration-1000">
          <h1 className="text-5xl sm:text-7xl font-extrabold text-white leading-tight tracking-tighter">
            Cultivate your <br />
            <span className="text-[#63FF9D]">{`Potential.`}</span>
          </h1>
          <p className="text-gray-400 text-lg max-w-md leading-relaxed">
            Join our collective ecosystem of learners. Watch your ideas branch
            out and connect in a space designed for organic growth.
          </p>
        </div>

        <div className="w-full max-w-md animate-in fade-in slide-in-from-right-8 duration-1000 delay-200">
          <div className="bg-[#080C0C]/60 backdrop-blur-3xl border border-white/15 rounded-[2.5rem] p-8 shadow-2xl relative">
            <header className="mb-8">
              <h2 className="text-3xl font-bold text-white mb-2">Create Account</h2>
              <p className="text-gray-400 text-sm">Start your intellectual journey today.</p>
            </header>

            <Form {...form}>
              <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
                <div className="space-y-2">
                  <label htmlFor="username" className="text-[10px] font-black text-gray-400 uppercase tracking-widest px-1">
                    Username
                  </label>
                  <FormField
                    name="username"
                    control={form.control}
                    render={({ field }) => (
                      <FormItem className="space-y-0">
                        <FormControl>
                          <Input
                            icon={<IconUser size={16} className="text-gray-400" />}
                            placeholder="username"
                            id="username"
                            {...field}
                            onChange={(e) => {
                              field.onChange(e);
                              debounce(e.target.value);
                            }}
                            wrapperClassName="focus-within:border-[#63FF9D]/40 focus-within:ring-2 focus-within:ring-[#63FF9D]/20 transition-all"
                          />
                        </FormControl>
                        {isCheckingUsername && (
                          <Loader2 className="animate-spin h-3 w-3 text-[#63FF9D] mt-1" />
                        )}
                        {usernameAvailable && (
                          <p className={`text-xs mt-1 ml-1 ${usernameAvailable === "Username is unique" ? "text-emerald-400" : "text-red-400"}`}>
                            {usernameAvailable}
                          </p>
                        )}
                        <FormMessage className="text-[10px] mt-1 ml-2 text-red-400 font-bold uppercase tracking-widest" />
                      </FormItem>
                    )}
                  />
                </div>

                <div className="space-y-2">
                  <label htmlFor="email" className="text-[10px] font-black text-gray-400 uppercase tracking-widest px-1">
                    Email Address
                  </label>
                  <FormField
                    name="email"
                    control={form.control}
                    render={({ field }) => (
                      <FormItem className="space-y-0">
                        <FormControl>
                          <Input
                            {...field}
                            id="email"
                            icon={<Mail size={16} className="text-gray-400" />}
                            placeholder="email"
                            wrapperClassName="focus-within:border-[#63FF9D]/40 focus-within:ring-2 focus-within:ring-[#63FF9D]/20 transition-all"
                          />
                        </FormControl>
                        <FormMessage className="text-[10px] mt-1 ml-2 text-red-400 font-bold uppercase tracking-widest" />
                      </FormItem>
                    )}
                  />
                </div>

                <div className="space-y-2">
                  <div className="flex justify-between items-center px-1 mb-2">
                    <label htmlFor="password" className="text-[10px] font-black text-gray-400 uppercase tracking-widest">
                      Password
                    </label>
                    <Link href="/forgot-password" className="text-[10px] font-bold text-[#63FF9D] hover:underline">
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
                            icon={<Lock size={16} className="text-gray-400" />}
                            wrapperClassName="focus-within:border-[#63FF9D]/40 focus-within:ring-2 focus-within:ring-[#63FF9D]/20 transition-all"
                          />
                        </FormControl>
                        <FormMessage className="text-[10px] mt-1 ml-2 text-red-400 font-bold uppercase tracking-widest" />
                      </FormItem>
                    )}
                  />
                </div>

                <Button
                  type="submit"
                  disabled={isSubmitting}
                  className="w-full bg-[#63FF9D] text-black font-black uppercase text-xs tracking-widest py-4 rounded-2xl flex items-center justify-center gap-2 hover:brightness-110 active:scale-95 transition-all shadow-[0_0_20px_rgba(99,255,157,0.25)]"
                >
                  {isSubmitting ? <Loader2 className="animate-spin" size={16} /> : "Sign Up"}
                </Button>
              </form>
            </Form>

            <div className="mt-8">
              <div className="relative flex items-center justify-center mb-6">
                <div className="absolute inset-0 flex items-center">
                  <div className="w-full border-t border-white/10" />
                </div>
                <span className="relative px-4 bg-[#080C0C]/60 text-[10px] font-black text-gray-500 uppercase tracking-widest">
                  Or Continue With
                </span>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  onClick={() => { window.location.href = `${API_URL}/api/auth/oauth/google`; }}
                  className="flex items-center justify-center gap-3 bg-white/5 border border-white/15 py-3 rounded-xl hover:bg-white/10 transition-colors"
                >
                  <Globe size={18} className="text-gray-300" />
                  <span className="text-xs font-bold text-gray-200">Google</span>
                </button>
                <button
                  type="button"
                  onClick={() => { window.location.href = `${API_URL}/api/auth/oauth/github`; }}
                  className="flex items-center justify-center gap-3 bg-white/5 border border-white/15 py-3 rounded-xl hover:bg-white/10 transition-colors"
                >
                  <Code2 size={18} className="text-gray-300" />
                  <span className="text-xs font-bold text-gray-200">GitHub</span>
                </button>
              </div>
            </div>

            <p className="mt-8 text-center text-xs text-gray-500">
              Already have an account?{" "}
              <Link href="/sign-in" className="text-[#63FF9D] font-bold hover:underline">Sign In</Link>
            </p>
          </div>
        </div>
      </div>

      <div className="w-full mt-auto">
        <Footer />
      </div>
    </main>
  );
};

export default SignUp;
