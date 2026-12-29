import { CommonModule } from '@angular/common';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ContactService } from './contact.service';
import { Contact, ContactInput } from './contact.model';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css',
})
export class AppComponent implements OnInit {
  private readonly contactsApi = inject(ContactService);

  contacts: Contact[] = [];
  form: ContactInput = this.emptyForm();
  editingId: number | null = null;
  loading = false;
  saving = false;
  error = '';

  ngOnInit(): void {
    this.loadContacts();
  }

  loadContacts(): void {
    this.loading = true;
    this.error = '';
    this.contactsApi.list().subscribe({
      next: (contacts) => {
        this.contacts = contacts;
        this.loading = false;
      },
      error: () => {
        this.error = 'Impossible de charger les contacts. Vérifiez que l’API est disponible.';
        this.loading = false;
      },
    });
  }

  edit(contact: Contact): void {
    this.editingId = contact.id;
    this.form = {
      name: contact.name,
      email: contact.email,
      phone: contact.phone,
    };
    this.error = '';
  }

  cancelEdit(): void {
    this.editingId = null;
    this.form = this.emptyForm();
  }

  save(): void {
    const payload: ContactInput = {
      name: this.form.name.trim(),
      email: this.form.email.trim(),
      phone: this.form.phone.trim(),
    };
    this.saving = true;
    this.error = '';

    const request = this.editingId === null
      ? this.contactsApi.create(payload)
      : this.contactsApi.update(this.editingId, payload);

    request.subscribe({
      next: () => {
        this.cancelEdit();
        this.saving = false;
        this.loadContacts();
      },
      error: (response: { error?: { error?: string } }) => {
        this.error = response.error?.error ?? 'Enregistrement impossible.';
        this.saving = false;
      },
    });
  }

  remove(contact: Contact): void {
    if (!window.confirm(`Supprimer le contact « ${contact.name} » ?`)) {
      return;
    }

    this.contactsApi.delete(contact.id).subscribe({
      next: () => this.loadContacts(),
      error: () => {
        this.error = 'Suppression impossible. Réessayez.';
      },
    });
  }

  private emptyForm(): ContactInput {
    return { name: '', email: '', phone: '' };
  }
}
