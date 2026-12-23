package notify

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"strings"
	texttemplate "text/template"
)

type RestaurantNewOrderData struct {
	OrderID     string
	Area        string
	TotalSantim int
}

//go:embed templates/order_confirmed.html templates/order_confirmed.txt templates/order_confirmed.subject templates/restaurant_new_order.html templates/restaurant_new_order.subject
var templateFiles embed.FS

type OrderConfirmationData struct {
	OrderID  string
	Area     string
	DishName string
}

type RenderedEmail struct {
	Subject   string
	PlainText string
	HTML      string
}

type Templates struct {
	subject           string
	html              *htmltemplate.Template
	text              *texttemplate.Template
	restaurantSubject string
	restaurantHTML    *htmltemplate.Template
	restaurantText    *texttemplate.Template
}

func NewTemplates() (*Templates, error) {
	subjectBytes, err := templateFiles.ReadFile(
		"templates/order_confirmed.subject",
	)
	if err != nil {
		return nil, fmt.Errorf("read email subject: %w", err)
	}

	htmlTpl, err := htmltemplate.ParseFS(
		templateFiles,
		"templates/order_confirmed.html",
	)

	restaurantSubjectBytes, err := templateFiles.ReadFile(
		"templates/restaurant_new_order.subject",
	)
	if err != nil {
		return nil, fmt.Errorf("read restaurant email subject: %w", err)
	}

	restaurantHTML, err := htmltemplate.ParseFS(
		templateFiles,
		"templates/restaurant_new_order.html",
	)
	if err != nil {
		return nil, fmt.Errorf("parse restaurant HTML template: %w", err)
	}

	restaurantText, err := texttemplate.New("restaurant_new_order.txt").Parse(
		"New order {{.OrderID}}\nArea: {{.Area}}\nTotal: {{.TotalSantim}} santim\n",
	)
	if err != nil {
		return nil, fmt.Errorf("parse restaurant text template: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("parse HTML email template: %w", err)
	}

	textTpl, err := texttemplate.ParseFS(
		templateFiles,
		"templates/order_confirmed.txt",
	)
	if err != nil {
		return nil, fmt.Errorf("parse text email template: %w", err)
	}

	return &Templates{
		subject:           strings.TrimSpace(string(subjectBytes)),
		html:              htmlTpl,
		text:              textTpl,
		restaurantSubject: strings.TrimSpace(string(restaurantSubjectBytes)),
		restaurantHTML:    restaurantHTML,
		restaurantText:    restaurantText,
	}, nil
}

func (t *Templates) RenderOrderConfirmation(data OrderConfirmationData,
) (RenderedEmail, error) {

	var htmlBuffer bytes.Buffer
	if err := t.html.Execute(&htmlBuffer, data); err != nil {
		return RenderedEmail{}, fmt.Errorf("render HTML email: %w", err)
	}

	var textBuffer bytes.Buffer
	if err := t.text.Execute(&textBuffer, data); err != nil {
		return RenderedEmail{}, fmt.Errorf("render text email: %w", err)
	}

	return RenderedEmail{
		Subject:   t.subject,
		PlainText: textBuffer.String(),
		HTML:      htmlBuffer.String(),
	}, nil
}

func BuildMIME(email RenderedEmail) ([]byte, error) {
	var message bytes.Buffer

	writer := multipart.NewWriter(&message)

	subject := mime.QEncoding.Encode("UTF-8", email.Subject)

	if _, err := fmt.Fprintf(
		&message,
		"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: multipart/alternative; boundary=%q\r\n"+
			"\r\n",
		subject,
		writer.Boundary(),
	); err != nil {
		return nil, fmt.Errorf("write email headers: %w", err)
	}

	plainHeader := make(textproto.MIMEHeader)
	plainHeader.Set(
		"Content-Type",
		"text/plain; charset=UTF-8",
	)
	plainHeader.Set(
		"Content-Transfer-Encoding",
		"quoted-printable",
	)

	plainPart, err := writer.CreatePart(plainHeader)
	if err != nil {
		return nil, fmt.Errorf("create plain-text part: %w", err)
	}

	plainEncoder := quotedprintable.NewWriter(plainPart)
	if _, err := io.WriteString(plainEncoder, email.PlainText); err != nil {
		return nil, fmt.Errorf("write plain-text email: %w", err)
	}
	if err := plainEncoder.Close(); err != nil {
		return nil, fmt.Errorf("finish plain-text email: %w", err)
	}

	htmlHeader := make(textproto.MIMEHeader)
	htmlHeader.Set(
		"Content-Type",
		"text/html; charset=UTF-8",
	)
	htmlHeader.Set(
		"Content-Transfer-Encoding",
		"quoted-printable",
	)

	htmlPart, err := writer.CreatePart(htmlHeader)
	if err != nil {
		return nil, fmt.Errorf("create HTML part: %w", err)
	}

	htmlEncoder := quotedprintable.NewWriter(htmlPart)
	if _, err := io.WriteString(htmlEncoder, email.HTML); err != nil {
		return nil, fmt.Errorf("write HTML email: %w", err)
	}
	if err := htmlEncoder.Close(); err != nil {
		return nil, fmt.Errorf("finish HTML email: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("finish MIME message: %w", err)
	}

	return message.Bytes(), nil
}

func (t *Templates) RenderRestaurantNewOrder(
	data RestaurantNewOrderData,
) (RenderedEmail, error) {
	var htmlBuffer bytes.Buffer

	if err := t.restaurantHTML.Execute(&htmlBuffer, data); err != nil {
		return RenderedEmail{}, fmt.Errorf(
			"render restaurant HTML email: %w",
			err,
		)
	}

	var textBuffer bytes.Buffer

	if err := t.restaurantText.Execute(&textBuffer, data); err != nil {
		return RenderedEmail{}, fmt.Errorf(
			"render restaurant text email: %w",
			err,
		)
	}

	return RenderedEmail{
		Subject:   t.restaurantSubject,
		PlainText: textBuffer.String(),
		HTML:      htmlBuffer.String(),
	}, nil
}
