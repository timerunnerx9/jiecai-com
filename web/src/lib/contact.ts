/**
 * Public contact address for 联系我们 mailto links.
 * Set NEXT_PUBLIC_CONTACT_EMAIL in the environment (e.g. Vercel).
 * When unset, contact mailto UI is hidden — never hardcode a real address.
 */
export const CONTACT_EMAIL = process.env.NEXT_PUBLIC_CONTACT_EMAIL?.trim() || "";

export const CONTACT_MAILTO = CONTACT_EMAIL ? `mailto:${CONTACT_EMAIL}` : "";

export const hasContactEmail = CONTACT_EMAIL.length > 0;
