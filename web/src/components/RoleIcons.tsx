const navy = "#1A2B3C";
const accent = "#F26522";

export function VolunteerIcon({ className = "h-12 w-12" }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 64" className={className} fill="none" aria-hidden>
      <circle cx="24" cy="24" r="7" stroke={navy} strokeWidth="2.5" />
      <circle cx="42" cy="26" r="5.5" stroke={navy} strokeWidth="2.5" />
      <path
        d="M10 50c2.5-9 9-14 18-14s15.5 5 18 14"
        stroke={navy}
        strokeWidth="2.5"
        strokeLinecap="round"
      />
      <path
        d="M36 50c1.5-6 5.5-9 11-9"
        stroke={accent}
        strokeWidth="2.5"
        strokeLinecap="round"
      />
    </svg>
  );
}

export function HelpIcon({ className = "h-12 w-12" }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 64" className={className} fill="none" aria-hidden>
      <path
        d="M20 38c0-8 5.5-14 12-14s12 6 12 14"
        stroke={navy}
        strokeWidth="2.5"
        strokeLinecap="round"
      />
      <path
        d="M24 38h16v7a8 8 0 0 1-16 0v-7Z"
        stroke={navy}
        strokeWidth="2.5"
        strokeLinejoin="round"
      />
      <path
        d="M32 14c-3 0-5.5 2.3-5.5 5.2 0 4.2 5.5 8.8 5.5 8.8s5.5-4.6 5.5-8.8C37.5 16.3 35 14 32 14Z"
        stroke={accent}
        strokeWidth="2.5"
        strokeLinejoin="round"
      />
    </svg>
  );
}
