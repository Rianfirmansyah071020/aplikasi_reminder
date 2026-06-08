"use client";

import type { ReactNode } from "react";
import Modal from "@/components/modal/Modal";

type Props = {
  open: boolean;
  title: string;
  description?: string;
  children: ReactNode;
  onClose: () => void;
  size?: "md" | "lg" | "xl" | "full";
};

export default function EntityModal({ open, title, description, children, onClose, size = "xl" }: Props) {
  return (
    <Modal isOpen={open} title={title} description={description} onClose={onClose} size={size}>
      {children}
    </Modal>
  );
}
