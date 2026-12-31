export interface Member {
  id: number;
  name: string;
  email: string;
  role: string;
  active: boolean;
  department: number;
  mentor: number;
}
export interface Department {
  id: number;
  name: string;
  description: string;
  lead: number;
  archived: boolean;
}
export interface Invitation {
  id: number;
  email: string;
  role: string;
  department: number;
  expires: string;
  status: string;
}
export interface Directory {
  members: Member[];
  departments: Department[];
  invitations: Invitation[];
}
