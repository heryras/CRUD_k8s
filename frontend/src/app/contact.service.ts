import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { Contact, ContactInput } from './contact.model';

@Injectable({ providedIn: 'root' })
export class ContactService {
  private readonly http = inject(HttpClient);
  private readonly endpoint = '/api/contacts';

  list(): Observable<Contact[]> {
    return this.http.get<Contact[]>(this.endpoint);
  }

  create(contact: ContactInput): Observable<Contact> {
    return this.http.post<Contact>(this.endpoint, contact);
  }

  update(id: number, contact: ContactInput): Observable<Contact> {
    return this.http.put<Contact>(`${this.endpoint}/${id}`, contact);
  }

  delete(id: number): Observable<void> {
    return this.http.delete<void>(`${this.endpoint}/${id}`);
  }
}
