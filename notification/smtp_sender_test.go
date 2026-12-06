package notification

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// servidorSMTP é um servidor SMTP mínimo, em memória, que grava o que o
// remetente manda. Não tem TLS; aceita AUTH PLAIN quando comAuth é true (o
// cliente só manda a senha sem TLS porque o servidor está em 127.0.0.1).
type servidorSMTP struct {
	escuta  net.Listener
	comAuth bool
	// recusar faz o servidor rejeitar o destinatário.
	recusar bool

	mu       sync.Mutex
	comandos []string
	dados    string
	pronto   chan struct{}
}

func novoServidorSMTP(t *testing.T, comAuth, recusar bool) *servidorSMTP {
	t.Helper()
	escuta, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	s := &servidorSMTP{escuta: escuta, comAuth: comAuth, recusar: recusar, pronto: make(chan struct{})}
	t.Cleanup(func() { _ = escuta.Close() })
	go s.atender()
	return s
}

func (s *servidorSMTP) porta() int {
	return s.escuta.Addr().(*net.TCPAddr).Port
}

func (s *servidorSMTP) atender() {
	defer close(s.pronto)
	conexao, err := s.escuta.Accept()
	if err != nil {
		return
	}
	defer conexao.Close()
	leitor := bufio.NewReader(conexao)
	responder := func(linha string) { _, _ = io.WriteString(conexao, linha+"\r\n") }

	responder("220 teste ESMTP")
	for {
		linha, err := leitor.ReadString('\n')
		if err != nil {
			return
		}
		comando := strings.TrimSpace(linha)
		s.mu.Lock()
		s.comandos = append(s.comandos, comando)
		s.mu.Unlock()

		switch verbo := strings.ToUpper(strings.SplitN(comando, " ", 2)[0]); verbo {
		case "EHLO":
			if s.comAuth {
				responder("250-teste")
				responder("250 AUTH PLAIN")
			} else {
				responder("250 teste")
			}
		case "AUTH":
			responder("235 autenticado")
		case "MAIL":
			responder("250 ok")
		case "RCPT":
			if s.recusar {
				responder("550 caixa inexistente")
			} else {
				responder("250 ok")
			}
		case "DATA":
			responder("354 pode mandar")
			var dados strings.Builder
			for {
				parte, err := leitor.ReadString('\n')
				if err != nil {
					return
				}
				if parte == ".\r\n" {
					break
				}
				dados.WriteString(parte)
			}
			s.mu.Lock()
			s.dados = dados.String()
			s.mu.Unlock()
			responder("250 aceito")
		case "QUIT":
			responder("221 tchau")
			return
		default:
			responder("250 ok")
		}
	}
}

// recebido espera a conversa terminar e devolve os comandos e a mensagem.
func (s *servidorSMTP) recebido(t *testing.T) ([]string, *mail.Message) {
	t.Helper()
	select {
	case <-s.pronto:
	case <-time.After(5 * time.Second):
		require.FailNow(t, "o servidor SMTP de teste não terminou a conversa")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dados == "" {
		return s.comandos, nil
	}
	mensagem, err := mail.ReadMessage(strings.NewReader(s.dados))
	require.NoError(t, err)
	return s.comandos, mensagem
}

func configDe(s *servidorSMTP) SMTPConfig {
	return SMTPConfig{Host: "127.0.0.1", Porta: s.porta(), Remetente: "Oficina <oficina@exemplo.com>", Prazo: 5 * time.Second}
}

func temComando(comandos []string, prefixo string) bool {
	for _, comando := range comandos {
		if strings.HasPrefix(strings.ToUpper(comando), prefixo) {
			return true
		}
	}
	return false
}

func TestSMTPSenderEntregaOEmail(t *testing.T) {
	servidor := novoServidorSMTP(t, false, false)
	sender, err := NewSMTPSender(configDe(servidor))
	require.NoError(t, err)

	corpo := "A ordem de serviço agora está: Em execução.\nAcompanhe pelo link: /andamento"
	err = sender.Send(context.Background(), Message{To: "maria@email.com", Subject: "Sua OS está em execução", Body: corpo})
	require.NoError(t, err)

	comandos, mensagem := servidor.recebido(t)
	require.True(t, temComando(comandos, "MAIL FROM:<OFICINA@EXEMPLO.COM>"))
	require.True(t, temComando(comandos, "RCPT TO:<MARIA@EMAIL.COM>"))
	require.False(t, temComando(comandos, "AUTH"), "sem usuário configurado não autentica")

	require.NotNil(t, mensagem)
	require.Equal(t, `"Oficina" <oficina@exemplo.com>`, mensagem.Header.Get("From"))
	require.Equal(t, "<maria@email.com>", mensagem.Header.Get("To"))
	assunto, err := new(mime.WordDecoder).DecodeHeader(mensagem.Header.Get("Subject"))
	require.NoError(t, err)
	require.Equal(t, "Sua OS está em execução", assunto, "acentos chegam inteiros")

	texto, err := io.ReadAll(quotedprintable.NewReader(mensagem.Body))
	require.NoError(t, err)
	require.Equal(t, corpo, strings.ReplaceAll(strings.TrimRight(string(texto), "\r\n"), "\r\n", "\n"))
}

func TestSMTPSenderAutenticaQuandoHaUsuario(t *testing.T) {
	servidor := novoServidorSMTP(t, true, false)
	config := configDe(servidor)
	config.Usuario, config.Senha = "oficina", "segredo"
	sender, err := NewSMTPSender(config)
	require.NoError(t, err)

	require.NoError(t, sender.Send(context.Background(), Message{To: "maria@email.com", Subject: "Oi", Body: "Olá"}))
	comandos, mensagem := servidor.recebido(t)
	require.True(t, temComando(comandos, "AUTH PLAIN"))
	require.NotNil(t, mensagem)
}

// Um assunto com quebra de linha não pode virar um cabeçalho novo.
func TestSMTPSenderNaoDeixaInjetarCabecalho(t *testing.T) {
	servidor := novoServidorSMTP(t, false, false)
	sender, err := NewSMTPSender(configDe(servidor))
	require.NoError(t, err)

	require.NoError(t, sender.Send(context.Background(), Message{
		To: "maria@email.com", Subject: "Aviso\r\nBcc: espiao@exemplo.com", Body: "Olá",
	}))
	_, mensagem := servidor.recebido(t)
	require.NotNil(t, mensagem)
	require.Empty(t, mensagem.Header.Get("Bcc"))
}

func TestSMTPSenderErros(t *testing.T) {
	t.Run("destinatário inválido não abre conexão", func(t *testing.T) {
		sender, err := NewSMTPSender(SMTPConfig{Host: "127.0.0.1", Porta: 1, Remetente: "oficina@exemplo.com"})
		require.NoError(t, err)
		for _, destino := range []string{"", "sem-arroba", "maria@email.com\r\nBcc: x@y.com"} {
			err := sender.Send(context.Background(), Message{To: destino, Subject: "Oi"})
			require.ErrorIs(t, err, ErrDestinatarioInvalido)
		}
	})
	t.Run("servidor fora do ar", func(t *testing.T) {
		escuta, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		porta := escuta.Addr().(*net.TCPAddr).Port
		require.NoError(t, escuta.Close())

		sender, err := NewSMTPSender(SMTPConfig{Host: "127.0.0.1", Porta: porta, Remetente: "oficina@exemplo.com", Prazo: 2 * time.Second})
		require.NoError(t, err)
		err = sender.Send(context.Background(), Message{To: "maria@email.com", Subject: "Oi"})
		require.ErrorContains(t, err, "conectar ao servidor de e-mail")
	})
	t.Run("servidor recusa o destinatário", func(t *testing.T) {
		servidor := novoServidorSMTP(t, false, true)
		sender, err := NewSMTPSender(configDe(servidor))
		require.NoError(t, err)
		err = sender.Send(context.Background(), Message{To: "maria@email.com", Subject: "Oi"})
		require.ErrorContains(t, err, "informar o destinatário")
	})
	t.Run("servidor que não responde estoura o prazo", func(t *testing.T) {
		escuta, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer escuta.Close()
		go func() {
			if conexao, err := escuta.Accept(); err == nil {
				defer conexao.Close()
				time.Sleep(2 * time.Second) // aceita e fica mudo
			}
		}()

		sender, err := NewSMTPSender(SMTPConfig{
			Host: "127.0.0.1", Porta: escuta.Addr().(*net.TCPAddr).Port, Remetente: "oficina@exemplo.com", Prazo: 200 * time.Millisecond,
		})
		require.NoError(t, err)
		inicio := time.Now()
		err = sender.Send(context.Background(), Message{To: "maria@email.com", Subject: "Oi"})
		require.Error(t, err)
		require.Less(t, time.Since(inicio), 1500*time.Millisecond, "o envio não pode prender a requisição")
	})
}

func TestNewSMTPSenderValidaAConfiguracao(t *testing.T) {
	_, err := NewSMTPSender(SMTPConfig{Remetente: "oficina@exemplo.com"})
	require.ErrorContains(t, err, "servidor SMTP não informado")

	_, err = NewSMTPSender(SMTPConfig{Host: "smtp.exemplo.com", Remetente: "sem-arroba"})
	require.ErrorContains(t, err, "remetente de e-mail inválido")

	sender, err := NewSMTPSender(SMTPConfig{Host: "smtp.exemplo.com", Remetente: "oficina@exemplo.com"})
	require.NoError(t, err)
	require.Equal(t, 587, sender.config.Porta, "porta padrão de envio com STARTTLS")
	require.Equal(t, prazoPadraoSMTP, sender.config.Prazo)
}
