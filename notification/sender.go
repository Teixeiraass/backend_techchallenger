package notification

import "context"

// Message é um aviso por e-mail ao cliente ou ao administrador (pedido de
// reposição de estoque).
type Message struct {
	To      string
	Subject string
	Body    string
}

// Sender é a porta de envio das notificações por e-mail (sistema externo).
// Adaptadores: SMTPSender (servidor SMTP de verdade), LogSender (só registra
// em log, quando não há SMTP configurado) e NoopSender (testes).
type Sender interface {
	Send(ctx context.Context, msg Message) error
}
