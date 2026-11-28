// The app mark (same arrow as brand/icon.svg).
export function BrandMark({ className = 'size-8' }: { className?: string }) {
  return (
    <svg viewBox="0 0 1024 1024" className={className} aria-hidden>
      <defs>
        <linearGradient id="brand-bg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#3B82F6" />
          <stop offset="0.55" stopColor="#1D4ED8" />
          <stop offset="1" stopColor="#1E3A8A" />
        </linearGradient>
      </defs>
      <rect width="1024" height="1024" rx="230" fill="url(#brand-bg)" />
      <g transform="translate(67 -67) rotate(45 512 512)">
        <polygon points="512,232 512,672 302,772" fill="#FFFFFF" />
        <polygon points="512,232 722,772 512,672" fill="#DCE6FF" />
      </g>
    </svg>
  );
}
