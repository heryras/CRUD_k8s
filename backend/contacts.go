package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type contact struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"createdAt"`
}

type contactInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func registerContactRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("GET /api/contacts", listContacts(db))
	mux.HandleFunc("POST /api/contacts", createContact(db))
	mux.HandleFunc("PUT /api/contacts/{id}", updateContact(db))
	mux.HandleFunc("DELETE /api/contacts/{id}", deleteContact(db))
}

func listContacts(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(),
			"SELECT id, name, email, phone, created_at FROM contacts ORDER BY name, id")
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load contacts")
			return
		}
		defer rows.Close()

		contacts := make([]contact, 0)
		for rows.Next() {
			var item contact
			if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Phone, &item.CreatedAt); err != nil {
				writeError(w, http.StatusInternalServerError, "could not read contacts")
				return
			}
			contacts = append(contacts, item)
		}
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read contacts")
			return
		}
		writeJSON(w, http.StatusOK, contacts)
	}
}

func createContact(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		input, ok := readContactInput(w, r)
		if !ok {
			return
		}
		result, err := db.ExecContext(r.Context(),
			"INSERT INTO contacts (name, email, phone) VALUES (?, ?, ?)",
			input.Name, input.Email, input.Phone,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create contact")
			return
		}
		id, err := result.LastInsertId()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create contact")
			return
		}
		item, err := scanContact(db.QueryRowContext(r.Context(),
			"SELECT id, name, email, phone, created_at FROM contacts WHERE id = ?", id))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not read created contact")
			return
		}
		writeJSON(w, http.StatusCreated, item)
	}
}

func updateContact(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := contactID(w, r)
		if !ok {
			return
		}
		input, ok := readContactInput(w, r)
		if !ok {
			return
		}
		_, err := db.ExecContext(r.Context(),
			"UPDATE contacts SET name = ?, email = ?, phone = ? WHERE id = ?",
			input.Name, input.Email, input.Phone, id,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not update contact")
			return
		}
		item, err := scanContact(db.QueryRowContext(r.Context(),
			"SELECT id, name, email, phone, created_at FROM contacts WHERE id = ?", id))
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "contact not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not update contact")
			return
		}
		writeJSON(w, http.StatusOK, item)
	}
}

func deleteContact(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := contactID(w, r)
		if !ok {
			return
		}
		result, err := db.ExecContext(r.Context(), "DELETE FROM contacts WHERE id = ?", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not delete contact")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not confirm contact deletion")
			return
		}
		if affected == 0 {
			writeError(w, http.StatusNotFound, "contact not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanContact(row rowScanner) (contact, error) {
	var item contact
	err := row.Scan(&item.ID, &item.Name, &item.Email, &item.Phone, &item.CreatedAt)
	return item, err
}

func readContactInput(w http.ResponseWriter, r *http.Request) (contactInput, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input contactInput
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return contactInput{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return contactInput{}, false
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	if err := validateContact(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return contactInput{}, false
	}
	return input, true
}

func validateContact(input contactInput) error {
	if input.Name == "" || input.Email == "" {
		return errors.New("name and email are required")
	}
	if len(input.Name) > 120 || len(input.Email) > 254 || len(input.Phone) > 40 {
		return errors.New("name, email, or phone exceeds the maximum length")
	}
	if !strings.Contains(input.Email, "@") || strings.HasPrefix(input.Email, "@") || strings.HasSuffix(input.Email, "@") {
		return errors.New("email must be a valid email address")
	}
	return nil
}

func contactID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "contact id must be a positive integer")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
