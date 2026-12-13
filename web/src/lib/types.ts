export type User = {
  id: string;
  name: string;
  email?: string;
  phone?: string;
  authProvider: string;
  isVolunteer: boolean;
};

export type HelpRequest = {
  id: string;
  userId?: string;
  story: string;
  phone: string;
  email?: string;
  contactName?: string;
  status: "new" | "contacted" | "in_progress" | "resolved" | string;
  notes?: string;
  createdAt: string;
  updatedAt: string;
};

export type Volunteer = {
  userId: string;
  fullName: string;
  phone: string;
  email?: string;
  city?: string;
  languages?: string;
  bio?: string;
  createdAt: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};
