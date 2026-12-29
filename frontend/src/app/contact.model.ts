export interface Contact {
  id: number;
  name: string;
  email: string;
  phone: string;
  createdAt: string;
}

export type ContactInput = Pick<Contact, 'name' | 'email' | 'phone'>;
