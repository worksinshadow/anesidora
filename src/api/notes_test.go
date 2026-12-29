package api

import (
	"errors"
	"testing"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"
)

func sealedNote(t *testing.T, body, password string) store.File {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	sealed, err := app.EncryptNote(body, password)
	if err != nil {
		t.Fatalf("EncryptNote: %v", err)
	}
	return store.File{Kind: "note", NoteBody: sealed, PasswordHash: &hash}
}

func openNote(t *testing.T, body string) store.File {
	t.Helper()
	return store.File{Kind: "note", NoteBody: body}
}

func TestNoteEditRemovePassword(t *testing.T) {
	f := sealedNote(t, "the note text", "pw1234")
	err := applyNoteEdits(&f, map[string]any{
		"remove_password":  true,
		"current_password": "pw1234",
	})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	if f.NoteBody != "the note text" {
		t.Fatalf("expected raw text after removal, got %q", f.NoteBody)
	}
	if f.PasswordHash != nil {
		t.Fatal("expected password hash cleared")
	}
}

func TestNoteEditWrongCurrentPassword(t *testing.T) {
	f := sealedNote(t, "text", "pw1234")
	err := applyNoteEdits(&f, map[string]any{
		"note":             "new text",
		"current_password": "nope",
	})
	var editErr *noteEditError
	if !asNoteEditError(err, &editErr) || editErr.status != 401 {
		t.Fatalf("expected 401, got %v", err)
	}
}

func TestNoteEditContentChangeWithoutPassword(t *testing.T) {
	f := sealedNote(t, "text", "pw1234")
	err := applyNoteEdits(&f, map[string]any{"note": "sneaky edit"})
	var editErr *noteEditError
	if !asNoteEditError(err, &editErr) || editErr.status != 400 {
		t.Fatalf("expected 400, got %v", err)
	}
}

func TestNoteEditRotatePassword(t *testing.T) {
	f := sealedNote(t, "keep me", "old-pass")
	err := applyNoteEdits(&f, map[string]any{
		"current_password": "old-pass",
		"new_password":     "new-pass",
	})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	got, err := app.DecryptNote(f.NoteBody, "new-pass")
	if err != nil || got != "keep me" {
		t.Fatalf("rotate failed: %q %v", got, err)
	}
	if !auth.VerifyPassword("new-pass", *f.PasswordHash) {
		t.Fatal("hash not updated to new password")
	}
}

func TestNoteEditContentResealed(t *testing.T) {
	f := sealedNote(t, "original", "pw1234")
	err := applyNoteEdits(&f, map[string]any{
		"note":             "edited body",
		"current_password": "pw1234",
	})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	got, err := app.DecryptNote(f.NoteBody, "pw1234")
	if err != nil || got != "edited body" {
		t.Fatalf("re-seal failed: %q %v", got, err)
	}
	if !auth.VerifyPassword("pw1234", *f.PasswordHash) {
		t.Fatal("password should be unchanged")
	}
}

func TestNoteEditMetaOnlyKeepsSeal(t *testing.T) {
	f := sealedNote(t, "untouched", "pw1234")
	original := f.NoteBody
	err := applyNoteEdits(&f, map[string]any{"name": "new title"})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	if f.NoteBody != original {
		t.Fatal("meta-only edit must not touch the sealed body")
	}
	if f.PasswordHash == nil {
		t.Fatal("meta-only edit must keep the seal")
	}
}

func TestNoteEditOpenNoteStaysRaw(t *testing.T) {
	f := openNote(t, "plain old note")
	err := applyNoteEdits(&f, map[string]any{"note": "updated plain"})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	if f.NoteBody != "updated plain" || app.IsSealedNote(f.NoteBody) {
		t.Fatalf("open note should stay raw, got %q", f.NoteBody)
	}
	if f.PasswordHash != nil {
		t.Fatal("open note must not gain a hash")
	}
}

func TestNoteEditOpenNoteSealed(t *testing.T) {
	f := openNote(t, "now sealed")
	err := applyNoteEdits(&f, map[string]any{
		"note":         "now sealed",
		"new_password": "pw1234",
	})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	if !app.IsSealedNote(f.NoteBody) {
		t.Fatal("expected sealed body")
	}
	got, err := app.DecryptNote(f.NoteBody, "pw1234")
	if err != nil || got != "now sealed" {
		t.Fatalf("decrypt after seal failed: %q %v", got, err)
	}
}

func TestNoteEditOmittedNoteKeepsBody(t *testing.T) {
	// A sealed-note save without the "note" key (owner never revealed it)
	// must leave the body alone even though password fields are empty.
	f := sealedNote(t, "safe", "pw1234")
	original := f.NoteBody
	err := applyNoteEdits(&f, map[string]any{"visibility": "private"})
	if err != nil {
		t.Fatalf("applyNoteEdits: %v", err)
	}
	if f.NoteBody != original {
		t.Fatal("omitted note must not wipe the sealed body")
	}
}

func asNoteEditError(err error, target **noteEditError) bool {
	return errors.As(err, target)
}