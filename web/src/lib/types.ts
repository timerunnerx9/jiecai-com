export type VolunteerStatus = "pending" | "approved" | "rejected" | "";

export type User = {
  id: string;
  name: string;
  email?: string;
  phone?: string;
  authProvider: string;
  isVolunteer: boolean;
  isAdmin?: boolean;
  locale?: string;
  createdAt?: string;
  updatedAt?: string;
  volunteerStatus?: VolunteerStatus;
};

export type RequestNote = {
  id: string;
  helpRequestId: string;
  volunteerUserId: string;
  volunteerName: string;
  body: string;
  createdAt: string;
};

export type Participant = {
  userId: string;
  fullName: string;
  joinedAt: string;
};

export type HelpStage =
  | "received"
  | "callback_confirm"
  | "gathering_info"
  | "filed_police"
  | "under_investigation"
  | "follow_up";

export type StageEvent = {
  id: string;
  helpRequestId: string;
  fromStage: string;
  toStage: string;
  changedByUserId?: string;
  changedByName?: string;
  note?: string;
  policeReportNumber?: string;
  createdAt: string;
};

export type HelpRequest = {
  id: string;
  shortId?: string;
  userId?: string;
  story: string;
  phone: string;
  email?: string;
  contactName?: string;
  status: "new" | "contacted" | "in_progress" | "resolved" | "closed" | "cancelled" | string;
  stage?: HelpStage | string;
  state?: string;
  city?: string;
  notes?: string | RequestNote[];
  createdAt: string;
  updatedAt: string;
  daysOpen?: number;
  participants?: Participant[];
  stageEvents?: StageEvent[];
  consentAgeAt?: string;
  consentContactAt?: string;
  consentTruthAt?: string;
  submitterRole?: "self" | "authorized" | string;
  piiMasked?: boolean;
};

export const HELP_STAGE_ORDER: HelpStage[] = [
  "received",
  "callback_confirm",
  "gathering_info",
  "filed_police",
  "under_investigation",
  "follow_up",
];

export const TERMINAL_STATUSES = new Set(["resolved", "closed", "cancelled"]);

export type HelpListResult = {
  items: HelpRequest[];
  total: number;
  page: number;
  pages: number;
};

export type VolunteerStats = {
  joinedCount: number;
  activeCount: number;
  resolvedCount: number;
  notesCount: number;
};

export type Volunteer = {
  userId: string;
  fullName: string;
  phone: string;
  email?: string;
  state?: string;
  city?: string;
  languages?: string;
  volunteerLanguages?: string[];
  volunteerDialects?: string[];
  dialectOther?: string;
  bio?: string;
  status?: VolunteerStatus | string;
  confidentialityAcceptedAt?: string;
  createdAt: string;
  updatedAt?: string;
};

export type FeatureRequest = {
  id: string;
  body: string;
  authorName?: string;
  createdAt: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};
