package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// SMTPConfig são os dados do servidor de e-mail. Usuario e Senha vazios
// enviam sem autenticação (servidores locais de teste, como o Mailpit).
type SMTPConfig struct {
	Host      string
	Porta     int
	Usuario   string
	Senha     string
	Remetente string
	// Prazo limita a conexão e o envio inteiro. Zero usa o padrão.
	Prazo time.Duration
}

const prazoPadraoSMTP = 10 * time.Second

// ErrDestinatarioInvalido indica um e-mail de destino que não dá para usar.
var ErrDestinatarioInvalido = errors.New("destinatário de e-mail inválido")

// SMTPSender entrega as notificações por um servidor SMTP. Usa STARTTLS
// quando o servidor oferece e só então se autentica.
type SMTPSender struct {
	config SMTPConfig
}

func NewSMTPSender(config SMTPConfig) (*SMTPSender, error) {
	if config.Host == "" {
		return nil, errors.New("servidor SMTP não informado")
	}
	if _, err := mail.ParseAddress(config.Remetente); err != nil {
		return nil, fmt.Errorf("remetente de e-mail inválido: %w", err)
	}
	if config.Porta == 0 {
		config.Porta = 587
	}
	if config.Prazo <= 0 {
		config.Prazo = prazoPadraoSMTP
	}
	return &SMTPSender{config: config}, nil
}

func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	destinatario, err := mail.ParseAddress(msg.To)
	if err != nil {
		return fmt.Errorf("%w: %q", ErrDestinatarioInvalido, msg.To)
	}
	remetente, _ := mail.ParseAddress(s.config.Remetente) // validado em NewSMTPSender

	ctx, cancelar := context.WithTimeout(ctx, s.config.Prazo)
	defer cancelar()

	endereco := net.JoinHostPort(s.config.Host, fmt.Sprint(s.config.Porta))
	conexao, err := (&net.Dialer{}).DialContext(ctx, "tcp", endereco)
	if err != nil {
		return fmt.Errorf("conectar ao servidor de e-mail: %w", err)
	}
	defer conexao.Close()
	if prazo, ok := ctx.Deadline(); ok {
		_ = conexao.SetDeadline(prazo)
	}

	cliente, err := smtp.NewClient(conexao, s.config.Host)
	if err != nil {
		return fmt.Errorf("iniciar a conversa SMTP: %w", err)
	}
	defer cliente.Close()

	if ok, _ := cliente.Extension("STARTTLS"); ok {
		if err := cliente.StartTLS(&tls.Config{ServerName: s.config.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("iniciar o TLS: %w", err)
		}
	}
	if s.config.Usuario != "" {
		// PlainAuth se recusa a mandar a senha por conexão sem TLS (a não
		// ser para localhost): a credencial nunca trafega em claro.
		if err := cliente.Auth(smtp.PlainAuth("", s.config.Usuario, s.config.Senha, s.config.Host)); err != nil {
			return fmt.Errorf("autenticar no servidor de e-mail: %w", err)
		}
	}

	if err := cliente.Mail(remetente.Address); err != nil {
		return fmt.Errorf("informar o remetente: %w", err)
	}
	if err := cliente.Rcpt(destinatario.Address); err != nil {
		return fmt.Errorf("informar o destinatário: %w", err)
	}
	corpo, err := cliente.Data()
	if err != nil {
		return fmt.Errorf("abrir o corpo do e-mail: %w", err)
	}
	if _, err := corpo.Write(montarEmail(remetente, destinatario, msg)); err != nil {
		return fmt.Errorf("escrever o e-mail: %w", err)
	}
	if err := corpo.Close(); err != nil {
		return fmt.Errorf("concluir o e-mail: %w", err)
	}
	return cliente.Quit()
}

// montarEmail escreve a mensagem no formato da RFC 5322, em texto puro
// UTF-8. O assunto vai codificado e sem quebras de linha, para que um texto
// vindo de fora não consiga injetar cabeçalhos.
func montarEmail(remetente, destinatario *mail.Address, msg Message) []byte {
	var email bytes.Buffer
	cabecalho := func(nome, valor string) {
		fmt.Fprintf(&email, "%s: %s\r\n", nome, valor)
	}
	cabecalho("From", remetente.String())
	cabecalho("To", destinatario.String())
	cabecalho("Subject", mime.QEncoding.Encode("utf-8", semQuebraDeLinha(msg.Subject)))
	cabecalho("Date", time.Now().Format(time.RFC1123Z))
	cabecalho("MIME-Version", "1.0")
	cabecalho("Content-Type", `text/plain; charset="utf-8"`)
	cabecalho("Content-Transfer-Encoding", "quoted-printable")
	email.WriteString("\r\n")

	corpo := quotedprintable.NewWriter(&email)
	_, _ = corpo.Write([]byte(msg.Body))
	_ = corpo.Close()
	return email.Bytes()
}

func semQuebraDeLinha(texto string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(texto)
}
