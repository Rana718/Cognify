import * as React from "react";

import { cn } from "@/lib/utils";

export interface InputProps
  extends React.InputHTMLAttributes<HTMLInputElement> {
  icon?: React.ReactNode;
  wrapperClassName?: string;
}

const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ className, type, icon, wrapperClassName, ...props }, ref) => {
    return (
      <div
        className={cn(
          "flex items-center gap-3 rounded-2xl px-4 py-3 bg-white/[0.05] border border-white/20 w-full",
          wrapperClassName,
        )}
      >
        {icon && <span className="shrink-0 text-gray-400">{icon}</span>}
        <input
          type={type}
          className={cn(
            "w-full min-w-0 border-none bg-transparent text-sm text-white placeholder:text-gray-500 focus:outline-none focus-visible:ring-0",
            className,
          )}
          ref={ref}
          {...props}
        />
      </div>
    );
  },
);
Input.displayName = "Input";

export { Input };
