import React from "react";
import {
  Sprout,
  Leaf,
  Sun,
  Moon,
  BookOpen,
  MessageCircle,
  ChevronRight,
} from "lucide-react";

export const ICON_MAP: Record<string, any> = {
  leaf: Leaf,
  sun: Sun,
  moon: Moon,
  sprout: Sprout,
  book: BookOpen,
  chat: MessageCircle,
};

export function Row({
  icon: Icon = Leaf,
  iconKey,
  title,
  sub,
  meta,
  click,
  t = 0,
  hideArrow = false,
}: {
  icon?: any;
  iconKey?: string;
  title: React.ReactNode;
  sub?: React.ReactNode;
  meta?: React.ReactNode;
  click: () => void;
  t?: number;
  hideArrow?: boolean;
}) {
  const ResolvedIcon = iconKey ? ICON_MAP[iconKey] || Leaf : Icon;
  return (
    <button
      className="row"
      style={hideArrow ? { opacity: 0.72 } : undefined}
      onClick={click}
    >
      <span className={"tile t" + t}>
        <ResolvedIcon />
      </span>
      <span className="grow">
        <span className="cut">{title}</span>
        {sub && <small className="cut">{sub}</small>}
      </span>
      {meta && <small className="rowMeta">{meta}</small>}
      {!hideArrow && <ChevronRight />}
    </button>
  );
}

export function Empty({ children }: { children: React.ReactNode }) {
  return (
    <div className="empty">
      <Sprout size={36} />
      <p>{children}</p>
    </div>
  );
}

export function Segmented<T extends string>({
  options,
  value,
  onChange,
  ariaLabel,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (v: T) => void;
  ariaLabel: string;
}) {
  return (
    <div className="segmented" role="group" aria-label={ariaLabel}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          className={value === o.value ? "segOn" : "segOff"}
          aria-pressed={value === o.value}
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}
