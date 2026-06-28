"use client";

import clsx from "clsx";
import type { ButtonHTMLAttributes, ReactNode } from "react";

type IconButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "warning" | "success" | "dark";

type IconButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "children"> & {
  label: string;
  icon: ReactNode;
  variant?: IconButtonVariant;
  rounded?: boolean;
};

export default function IconButton({
  label,
  icon,
  variant = "secondary",
  rounded = true,
  className,
  type = "button",
  ...props
}: IconButtonProps) {
  return (
    <button
      {...props}
      type={type}
      aria-label={label}
      title={label}
      className={clsx(
        "icon-button",
        `icon-button-${variant}`,
        rounded && "icon-button-rounded",
        className,
      )}
    >
      {icon}
      <span className="sr-only">{label}</span>
      <span className="icon-button-tooltip" role="tooltip">{label}</span>
    </button>
  );
}
