package notify

import (
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

func TestBuildMIME(t *testing.T) {
	email := RenderedEmail{
		Subject:   "Addis Eats order confirmed",
		PlainText: "Your order ORD-12345 is confirmed.",
		HTML:      "<h1>Your order ORD-12345 is confirmed.</h1>",
	}

	raw, err := BuildMIME(email)
	if err != nil {
		t.Fatal(err)
	}

	message, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}

	if message.Header.Get("MIME-Version") != "1.0" {
		t.Error("expected MIME-Version 1.0")
	}

	subject, err := (&mime.WordDecoder{}).DecodeHeader(
		message.Header.Get("Subject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if subject != email.Subject {
		t.Errorf("subject = %q, want %q", subject, email.Subject)
	}

	mediaType, params, err := mime.ParseMediaType(
		message.Header.Get("Content-Type"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if mediaType != "multipart/alternative" {
		t.Fatalf("content type = %q", mediaType)
	}

	reader := multipart.NewReader(
		message.Body,
		params["boundary"],
	)

	var plainFound, htmlFound bool

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}

		contentType, _, err := mime.ParseMediaType(
			part.Header.Get("Content-Type"),
		)
		if err != nil {
			t.Fatal(err)
		}

		content, err := io.ReadAll(quotedprintable.NewReader(part))
		if err != nil {
			t.Fatal(err)
		}

		switch contentType {
		case "text/plain":
			plainFound = strings.Contains(
				string(content),
				email.PlainText,
			)
		case "text/html":
			htmlFound = strings.Contains(
				string(content),
				email.HTML,
			)
		}
	}

	if !plainFound {
		t.Error("plain-text alternative was not found")
	}

	if !htmlFound {
		t.Error("HTML alternative was not found")
	}
}
