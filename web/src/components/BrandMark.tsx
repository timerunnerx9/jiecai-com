/** LocPin mark — thin-line style matching homepage icons (option C). */
export function BrandMark({ className = "h-10 w-10" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <path
        d="M24 5C15.2 5 9 11.4 9 19.8C9 30.5 24 43 24 43C24 43 39 30.5 39 19.8C39 11.4 32.8 5 24 5Z"
        stroke="#1A2B3C"
        strokeWidth="2.5"
        strokeLinejoin="round"
      />
      <path
        d="M24 17.2C21.6 14.9 18 16.8 18 19.8C18 22.1 19.9 23.8 24 26.8C28.1 23.8 30 22.1 30 19.8C30 16.8 26.4 14.9 24 17.2Z"
        stroke="#F26522"
        strokeWidth="2.2"
        strokeLinejoin="round"
      />
    </svg>
  );
}
