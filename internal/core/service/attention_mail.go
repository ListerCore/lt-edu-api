package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"api/internal/core/domain"
	"api/internal/core/port"
)

// publicMailLayout wraps the body of a mail to a site's visitor (no account involved, so no "si no fuiste tú")
func publicMailLayout(title, provider, body string) string {
	return `<!doctype html><html lang="es"><body style="margin:0;background:#f4f4f5;font-family:Arial,Helvetica,sans-serif;color:#18181b">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center" style="padding:32px 16px">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border-radius:12px;padding:32px">` +
		`<tr><td><p style="margin:0 0 8px;font-size:12px;color:#71717a">` + html.EscapeString(provider) + `</p>` +
		`<h1 style="margin:0 0 16px;font-size:20px">` + html.EscapeString(title) + `</h1>` + body +
		`<p style="margin:24px 0 0;font-size:12px;color:#71717a">Recibiste este correo porque escribiste desde el sitio web de ` +
		html.EscapeString(provider) + `. Tus datos se tratan conforme a la Ley N.° 29733.</p>` +
		`</td></tr></table></td></tr></table></body></html>`
}

func firstWord(s string) string {
	if parts := strings.Fields(s); len(parts) > 0 {
		return parts[0]
	}
	return ""
}

var limaDateTime = func(t time.Time) string { return t.In(domain.Lima).Format("02/01/2006 15:04") }

func civil(t time.Time) string { return t.Format("02/01/2006") }

func contactAckMail(r domain.ContactRequest, provider string) port.Mail {
	name := firstWord(r.FullName)
	topic := contactTopicLabels[r.Topic]
	return port.Mail{
		To:      r.Email,
		Subject: "Recibimos tu consulta · " + provider,
		Text: fmt.Sprintf("Hola %s,\n\nRecibimos tu consulta sobre «%s» el %s. Secretaría te responderá a este correo.\n\nTu mensaje:\n%s\n\n%s\n",
			name, topic, limaDateTime(r.CreatedAt), r.Message, provider),
		HTML: publicMailLayout("Recibimos tu consulta", provider,
			fmt.Sprintf(`<p style="margin:0 0 16px">Hola %s, recibimos tu consulta sobre <strong>%s</strong> el %s. Secretaría te responderá a este correo.</p>`+
				`<p style="margin:0 0 8px;color:#52525b">Tu mensaje:</p><p style="margin:0;white-space:pre-wrap;background:#f4f4f5;border-radius:8px;padding:12px">%s</p>`,
				html.EscapeString(name), html.EscapeString(topic), limaDateTime(r.CreatedAt), html.EscapeString(r.Message))),
	}
}

func amountText(cents *int64) string {
	if cents == nil {
		return "—"
	}
	return fmt.Sprintf("S/ %d.%02d", *cents/100, *cents%100)
}

// complaintRows are the fields of the sheet, in the order of the printed format
func complaintRows(c domain.Complaint) [][2]string {
	rows := [][2]string{
		{"Hoja de reclamación N.°", c.Code},
		{"Fecha de registro", limaDateTime(c.FiledAt)},
		{"Proveedor", c.ProviderName},
	}
	if c.ProviderAddress != "" {
		rows = append(rows, [2]string{"Domicilio del proveedor", c.ProviderAddress})
	}
	rows = append(rows,
		[2]string{"Consumidor", c.FullName},
		[2]string{"Documento", documentTypeLabels[c.DocumentType] + " " + c.DocumentNumber},
		[2]string{"Domicilio", c.Address},
		[2]string{"Teléfono", c.Phone},
		[2]string{"Correo", c.Email},
	)
	if c.GuardianName != "" {
		rows = append(rows, [2]string{"Padre, madre o apoderado", c.GuardianName})
	}
	rows = append(rows,
		[2]string{"Bien contratado", c.ServiceDescription},
		[2]string{"Monto reclamado", amountText(c.AmountCents)},
		[2]string{"Tipo", complaintKindLabels[c.Kind]},
		[2]string{"Detalle", c.Detail},
		[2]string{"Pedido", c.Request},
		[2]string{"Plazo de respuesta", civil(c.DueOn) + " (15 días hábiles)"},
	)
	return rows
}

func rowsText(rows [][2]string) string {
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "%s: %s\n", r[0], r[1])
	}
	return b.String()
}

func rowsHTML(rows [][2]string) string {
	var b strings.Builder
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:14px">`)
	for _, r := range rows {
		fmt.Fprintf(&b, `<tr><td style="padding:6px 8px 6px 0;color:#52525b;vertical-align:top;width:40%%">%s</td><td style="padding:6px 0;white-space:pre-wrap">%s</td></tr>`,
			html.EscapeString(r[0]), html.EscapeString(r[1]))
	}
	b.WriteString(`</table>`)
	return b.String()
}

const complaintNotice = "La formulación del reclamo no impide acudir a otras vías de solución de controversias ni es requisito previo para interponer una denuncia ante el INDECOPI."

func complaintCopyMail(c domain.Complaint) port.Mail {
	rows := complaintRows(c)
	intro := fmt.Sprintf("Registramos tu %s en el Libro de Reclamaciones con el N.° %s. Te responderemos a este correo a más tardar el %s.",
		strings.ToLower(complaintKindLabels[c.Kind]), c.Code, civil(c.DueOn))
	return port.Mail{
		To:      c.Email,
		Subject: "Copia de tu hoja de reclamación " + c.Code + " · " + c.ProviderName,
		Text:    fmt.Sprintf("Hola %s,\n\n%s\n\n%s\n%s\n\n%s\n", firstWord(c.FullName), intro, rowsText(rows), complaintNotice, c.ProviderName),
		HTML: publicMailLayout("Copia de tu hoja de reclamación", c.ProviderName,
			fmt.Sprintf(`<p style="margin:0 0 16px">Hola %s. %s</p>%s<p style="margin:16px 0 0;font-size:12px;color:#52525b">%s</p>`,
				html.EscapeString(firstWord(c.FullName)), html.EscapeString(intro), rowsHTML(rows), html.EscapeString(complaintNotice))),
	}
}

func complaintAnswerMail(c domain.Complaint) port.Mail {
	answered := ""
	if c.AnsweredAt != nil {
		answered = limaDateTime(*c.AnsweredAt)
	}
	intro := fmt.Sprintf("Te enviamos la respuesta a tu hoja de reclamación N.° %s, registrada el %s.", c.Code, limaDateTime(c.FiledAt))
	return port.Mail{
		To:      c.Email,
		Subject: "Respuesta a tu hoja de reclamación " + c.Code + " · " + c.ProviderName,
		Text: fmt.Sprintf("Hola %s,\n\n%s\n\nRespuesta del proveedor (%s):\n%s\n\nTu pedido:\n%s\n\n%s\n%s\n", firstWord(c.FullName), intro, answered,
			c.Response, c.Request, complaintNotice, c.ProviderName),
		HTML: publicMailLayout("Respuesta a tu hoja de reclamación", c.ProviderName,
			fmt.Sprintf(`<p style="margin:0 0 16px">Hola %s. %s</p>`+
				`<p style="margin:0 0 8px;color:#52525b">Respuesta del proveedor (%s):</p><p style="margin:0 0 16px;white-space:pre-wrap;background:#f4f4f5;border-radius:8px;padding:12px">%s</p>`+
				`<p style="margin:0 0 8px;color:#52525b">Tu pedido:</p><p style="margin:0;white-space:pre-wrap">%s</p>`+
				`<p style="margin:16px 0 0;font-size:12px;color:#52525b">%s</p>`,
				html.EscapeString(firstWord(c.FullName)), html.EscapeString(intro), html.EscapeString(answered), html.EscapeString(c.Response),
				html.EscapeString(c.Request), html.EscapeString(complaintNotice))),
	}
}

// csvCell neutralizes spreadsheet formulas (CSV injection): a cell starting with = + - @ or a control character is
// read as text
func csvCell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

var complaintCSVHeader = []string{"N.° de hoja", "Fecha de registro", "Proveedor", "Domicilio del proveedor", "Consumidor", "Tipo de documento",
	"N.° de documento", "Domicilio", "Teléfono", "Correo", "Apoderado", "Bien contratado", "Monto reclamado (S/)", "Tipo", "Detalle", "Pedido",
	"Fecha límite", "Estado", "Respuesta", "Fecha de respuesta", "Respondió", "Copia por correo", "Respuesta por correo"}

var complaintStatusLabels = map[string]string{domain.ComplaintPending: "Pendiente", domain.ComplaintAnswered: "Respondida"}
var mailStatusLabels = map[string]string{domain.MailNone: "—", domain.MailPending: "Pendiente", domain.MailSent: "Enviado",
	domain.MailFailed: "Falló", domain.MailSkipped: "Omitido"}

// complaintsCSV is the book as CSV, UTF-8 with BOM so Excel reads the accents
func complaintsCSV(rows []domain.Complaint) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	if err := w.Write(complaintCSVHeader); err != nil {
		return nil, err
	}
	for _, c := range rows {
		amount, answeredAt := "", ""
		if c.AmountCents != nil {
			amount = strconv.FormatInt(*c.AmountCents/100, 10) + "." + fmt.Sprintf("%02d", *c.AmountCents%100)
		}
		if c.AnsweredAt != nil {
			answeredAt = limaDateTime(*c.AnsweredAt)
		}
		record := []string{c.Code, limaDateTime(c.FiledAt), c.ProviderName, c.ProviderAddress, c.FullName, documentTypeLabels[c.DocumentType],
			c.DocumentNumber, c.Address, c.Phone, c.Email, c.GuardianName, c.ServiceDescription, amount, complaintKindLabels[c.Kind], c.Detail,
			c.Request, civil(c.DueOn), complaintStatusLabels[c.Status], c.Response, answeredAt, c.AnsweredByName, mailStatusLabels[c.MailStatus],
			mailStatusLabels[c.ResponseMailStatus]}
		for i := range record {
			record[i] = csvCell(record[i])
		}
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return b.Bytes(), w.Error()
}
