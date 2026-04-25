export interface User {
  email: string;
  roles: string[];
}

export interface Item {
  id: number;
  name: string;
  description: string;
  price: number;
  stock: number;
  created_at: string;
  updated_at: string;
}

export interface HistoryEntry {
  version: number;
  changed_by_user: string;
  changed_at: string;
  change_description: string;
}

export interface AuthResponse {
  token?: string;
  AccessToken?: string;
  access_token?: string;
  user?: User;
}
