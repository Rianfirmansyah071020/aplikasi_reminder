"use client";

import { useEffect, useState, type CSSProperties, type InputHTMLAttributes } from "react";

type HydrationSafeInputProps = InputHTMLAttributes<HTMLInputElement> & {
  placeholderClassName?: string;
};

const placeholderStyle: CSSProperties = {
  display: "block",
  minHeight: "2.75rem",
};

/**
 * Renders the real input only after React hydration is complete.
 * This prevents browser extensions or legacy autocomplete scripts from mutating
 * SSR input attributes/classes before React hydrates the page.
 */
export default function HydrationSafeInput({
  className,
  placeholderClassName,
  autoComplete = "off",
  ...props
}: HydrationSafeInputProps) {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  if (!mounted) {
    return (
      <span
        aria-hidden="true"
        className={placeholderClassName ?? className}
        data-hydration-placeholder="input"
        style={placeholderStyle}
      />
    );
  }

  return (
    <input
      {...props}
      autoComplete={autoComplete}
      className={className}
      data-no-autocomplete="true"
      suppressHydrationWarning
    />
  );
}
